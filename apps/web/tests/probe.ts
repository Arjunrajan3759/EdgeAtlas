import { Code, ConnectError } from "@connectrpc/connect";
import { clients } from "../src/lib/api/client";
import { ErrorDetailSchema } from "../src/lib/generated/edgeatlas/v1/foundation_pb";

const id = "b139ac7f-ac97-920b-692f-8c70f5ab8753";
async function denied(code: Code, call: Promise<unknown>) {
  try {
    await call;
  } catch (err) {
    const e = ConnectError.from(err);
    if (
      e.code !== code ||
      !e.metadata.get("x-request-id") ||
      e.findDetails(ErrorDetailSchema)[0]?.requestId !==
        e.metadata.get("x-request-id") ||
      /SELECT|pgx|panic|P3_CANARY/i.test(e.message)
    )
      throw e;
    return;
  }
  throw Error("unexpected success");
}
export async function probe(base = "/rpc") {
  const { catalogue, workspace, health } = clients(base);
  if (!(await health.live({})).live || !(await health.ready({})).ready)
    throw Error("health");
  const { product: p, releaseId } = await catalogue.getVariant({ id });
  if (
    !p ||
    p.id !== id ||
    p.revisionId !== "18ce5ff0-19d7-aa48-f649-fbb2f3ef9d15" ||
    !releaseId ||
    p.price?.amount !== "19999.9901" ||
    p.price.currency !== "INR" ||
    !p.price.observedAt ||
    p.memory.length !== 6 ||
    p.memory.some((m) => m.unit !== "bytes") ||
    p.memory[0].value !== undefined ||
    p.memory[3].value !== 0n ||
    p.memory[5].value !== 8589934592n
  )
    throw Error("wire mismatch");
  for (const size of [-1, 101])
    await denied(
      Code.InvalidArgument,
      catalogue.listVariants({ page: { size } }),
    );
  await denied(
    Code.InvalidArgument,
    catalogue.listVariants({ minimumBytes: 2n, maximumBytes: 1n }),
  );
  await denied(Code.InvalidArgument, catalogue.getVariant({ id: "P3_CANARY" }));
  await denied(
    Code.NotFound,
    catalogue.getVariant({ id: "00000000-0000-4000-8000-000000000001" }),
  );
  await denied(
    Code.FailedPrecondition,
    catalogue.getVariant({
      id,
      releaseId: "00000000-0000-4000-8000-000000000001",
    }),
  );
  await denied(Code.Unauthenticated, workspace.save({ name: "P3_CANARY" }));
  const list = await catalogue.listVariants({ page: { size: 20 } });
  if (list.releaseId !== releaseId || list.total !== list.products.length)
    throw Error("unexpected publication");
  await denied(
    Code.FailedPrecondition,
    catalogue.listVariants({ releaseId: id }),
  );
  return JSON.stringify({ releaseId, product: p }, (_, v) =>
    typeof v === "bigint" ? v.toString() : v,
  );
}
