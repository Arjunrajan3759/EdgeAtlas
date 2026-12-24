import { createClient } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";
import {
  CatalogueService,
  ComparisonService,
  RecommendationService,
  AdministrationService,
  IdentityService,
  HealthService,
  WorkspaceService,
} from "../generated/edgeatlas/v1/foundation_pb";

export function clients(baseUrl = "/rpc") {
  const transport = createConnectTransport({ baseUrl, defaultTimeoutMs: 5000 });
  return {
    recommendations: createClient(RecommendationService, transport),
    comparison: createClient(ComparisonService, transport),
    catalogue: createClient(CatalogueService, transport),
    admin: createClient(AdministrationService, transport),
    identity: createClient(IdentityService, transport),
    health: createClient(HealthService, transport),
    workspace: createClient(WorkspaceService, transport),
  };
}

export function variantQuery(id: string, releaseId?: string) {
  id = id.trim().toLowerCase();
  releaseId = releaseId?.trim().toLowerCase() || undefined;
  return {
    queryKey: ["variant", id, releaseId] as const,
    queryFn: ({ signal }: { signal: AbortSignal }) =>
      clients().catalogue.getVariant({ id, releaseId }, { signal }),
  };
}
