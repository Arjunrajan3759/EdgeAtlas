// Match the ordered benchmark fields projected in discovery.sql.
export function protocol(workload: string) {
  if (!workload) return "";
  const [model, version, shape, precision, runtime, batch, method, conditions] =
    JSON.parse(workload);
  return [
    model + " v" + version,
    "input " + shape,
    precision,
    runtime,
    "batch " + batch,
    method,
    conditions,
  ].join(" · ");
}
