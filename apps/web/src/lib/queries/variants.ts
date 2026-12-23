import { createQuery, type QueryClient } from "@tanstack/svelte-query";
import { variantQuery } from "$lib/api/client";
export function useVariant(id: () => string) {
  return createQuery(() => ({
    ...variantQuery(id()),
    staleTime: 15 * 60 * 1000,
    retry: false,
    enabled: !!id(),
  }));
}
export function refreshVariant(client: QueryClient, id: string) {
  return client.invalidateQueries({
    queryKey: variantQuery(id).queryKey,
    exact: true,
  });
}
export async function clearPrivateData(client: QueryClient) {
  const scope = { queryKey: ["private"] };
  await client.cancelQueries(scope);
  client.removeQueries(scope);
}
