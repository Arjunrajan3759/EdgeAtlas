package transport

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"buf.build/go/protovalidate"
	"connectrpc.com/connect"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/Arjunrajan3759/EdgeAtlas/apps/server/internal/database"
	v1 "github.com/Arjunrajan3759/EdgeAtlas/apps/server/internal/generated/edgeatlas/v1"
	rpc "github.com/Arjunrajan3759/EdgeAtlas/apps/server/internal/generated/edgeatlas/v1/edgeatlasv1connect"
)

type Reader interface {
	PublicVariant(context.Context, database.ID) (database.PublicProduct, error)
}

type server struct {
	store Reader
	ready func(context.Context) bool
}

func Mount(r chi.Router, reader Reader, ready func(context.Context) bool, log *slog.Logger) {
	s := server{reader, ready}
	opts := []connect.HandlerOption{connect.WithReadMaxBytes(64 << 10), connect.WithInterceptors(boundary(log))}
	r.Mount(rpc.NewHealthServiceHandler(s, opts...))
	r.Mount(rpc.NewCatalogueServiceHandler(s, opts...))
	r.Mount(rpc.NewWorkspaceServiceHandler(s, opts...))
}

func failure(code connect.Code) *connect.Error {
	return connect.NewError(code, errors.New(code.String()))
}

func boundary(log *slog.Logger) connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (res connect.AnyResponse, err error) {
			start := time.Now()
			id := uuid.NewString()
			ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
			defer cancel()
			defer func() {
				if recover() != nil {
					err = failure(connect.CodeInternal)
				}
				outcome := "ok"
				if err != nil {
					code := connect.CodeOf(err)
					if code == connect.CodeUnknown {
						code = connect.CodeInternal
					}
					safe := failure(code)
					if code == connect.CodeResourceExhausted {
						safe.Meta().Set("Retry-After", "900")
					}
					safe.Meta().Set("X-Request-ID", id)
					detail, e := connect.NewErrorDetail(&v1.ErrorDetail{RequestId: id})
					if e == nil {
						safe.AddDetail(detail)
					}
					res = nil
					err = safe
					outcome = code.String()
				} else {
					res.Header().Set("X-Request-ID", id)
				}
				log.Info("rpc", "request_id", id, "method", req.Spec().Procedure, "outcome", outcome, "duration_us", time.Since(start).Microseconds())
			}()
			if req.Spec().Procedure == rpc.WorkspaceServiceSaveProcedure {
				return nil, failure(connect.CodeUnauthenticated)
			}
			if e := protovalidate.Validate(req.Any().(proto.Message)); e != nil {
				return nil, failure(connect.CodeInvalidArgument)
			}
			return next(ctx, req)
		}
	}
}

func (server) Live(context.Context, *connect.Request[v1.LiveRequest]) (*connect.Response[v1.LiveResponse], error) {
	return connect.NewResponse(&v1.LiveResponse{Live: true}), nil
}
func (s server) Ready(ctx context.Context, _ *connect.Request[v1.ReadyRequest]) (*connect.Response[v1.ReadyResponse], error) {
	if !s.ready(ctx) {
		return nil, failure(connect.CodeUnavailable)
	}
	return connect.NewResponse(&v1.ReadyResponse{Ready: true}), nil
}
func (server) Save(context.Context, *connect.Request[v1.SaveRequest]) (*connect.Response[v1.SaveResponse], error) {
	return nil, failure(connect.CodeUnauthenticated)
}
func (server) ListVariants(_ context.Context, req *connect.Request[v1.ListVariantsRequest]) (*connect.Response[v1.ListVariantsResponse], error) {
	m := req.Msg
	if m.MinimumBytes != nil && m.MaximumBytes != nil && *m.MinimumBytes > *m.MaximumBytes {
		return nil, failure(connect.CodeInvalidArgument)
	}
	return nil, failure(connect.CodeUnimplemented)
}
func (s server) GetVariant(ctx context.Context, req *connect.Request[v1.GetVariantRequest]) (*connect.Response[v1.GetVariantResponse], error) {
	id, err := uuid.Parse(req.Msg.Id)
	if err != nil {
		return nil, failure(connect.CodeInvalidArgument)
	}
	p, err := s.store.PublicVariant(ctx, database.ID(id))
	switch {
	case errors.Is(ctx.Err(), context.Canceled):
		return nil, failure(connect.CodeCanceled)
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return nil, failure(connect.CodeDeadlineExceeded)
	case errors.Is(err, pgx.ErrNoRows):
		return nil, failure(connect.CodeNotFound)
	case err != nil:
		return nil, failure(connect.CodeUnavailable)
	}
	release := uuid.UUID(p.Release).String()
	if req.Msg.ReleaseId != nil && req.Msg.GetReleaseId() != release {
		return nil, failure(connect.CodeFailedPrecondition)
	}
	product := &v1.Product{Id: uuid.UUID(p.Variant).String(), RevisionId: uuid.UUID(p.Revision).String(), Model: p.Model}
	for _, value := range p.Memory {
		product.Memory = append(product.Memory, &v1.Capacity{Value: value, Unit: "bytes"})
	}
	if p.Amount != "" {
		product.Price = &v1.Money{Amount: p.Amount, Currency: p.Currency, ObservedAt: timestamppb.New(p.Observed)}
	}
	return connect.NewResponse(&v1.GetVariantResponse{Product: product, ReleaseId: release}), nil
}
