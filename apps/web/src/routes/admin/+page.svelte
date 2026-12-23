<script lang="ts">
  import { onMount } from "svelte";
  import { create } from "@bufbuild/protobuf";
  import { useQueryClient } from "@tanstack/svelte-query";
  import { Code, ConnectError } from "@connectrpc/connect";
  import {
    BoardSchema,
    type Editorial,
    type AuditResponse,
    type ReleasedBoard,
  } from "$lib/generated/edgeatlas/v1/foundation_pb";
  import { clients } from "$lib/api/client";
  import { clearPrivateData } from "$lib/queries/variants";
  import { resolve } from "$app/paths";
  const groups = {
    Identity: [
      "maker",
      "family",
      "model",
      "part",
      "category",
      "host",
      "lifecycle",
      "compatibility",
    ],
    "Operating profile": ["profile", "ai", "value", "unit", "scope"],
    "Manufacturer evidence": [
      "url",
      "title",
      "section",
      "retrieved",
      "compatibilityUrl",
      "compatibilityDate",
      "lifecycleUrl",
      "lifecycleDate",
    ],
    "Disputed AI peak": ["otherValue", "otherUrl", "otherDate"],
    Offer: [
      "seller",
      "amount",
      "country",
      "currency",
      "stock",
      "observed",
      "offerUrl",
      "bundle",
    ],
  } as const;
  const options: Record<string, string[]> = {
    category: ["sbc", "kit", "module", "accelerator", "system"],
    host: ["true", "false"],
    lifecycle: ["active", "unknown", "discontinued"],
    scope: ["chip", "board", "system"],
    stock: ["in", "out", "unknown"],
    unit: ["TOPS"],
  };
  const cache = useQueryClient();
  const { identity, admin } = clients();
  let csrf = $state(""),
    note = $state("Checking administrator access"),
    reason = $state(""),
    csv = $state(""),
    busy = $state(false);
  let edit = $state<Editorial>(),
    source = $state<ReleasedBoard>(),
    audit = $state<AuditResponse>();
  let board = $state(create(BoardSchema));
  let items = $state<ReleasedBoard[]>([]);
  let account = $state(""),
    role = $state("member"),
    active = $state(true),
    version = $state(1);
  let epoch = 0;
  let timer: ReturnType<typeof setTimeout>;
  let channel: BroadcastChannel;
  function reset() {
    edit = undefined;
    source = undefined;
    board = create(BoardSchema);
    csv = "";
  }
  function lock() {
    epoch++;
    clearTimeout(timer);
    reset();
    reason = account = csrf = "";
    items = [];
    audit = undefined;
    note = "Sign in with a verified administrator account.";
    void clearPrivateData(cache);
  }
  async function load() {
    lock();
    const id = epoch;
    try {
      const me = await identity.currentUser({});
      if (id !== epoch || me.user?.role !== "admin") return;
      csrf = me.csrf;
      note = "Ready";
      timer = setTimeout(lock, 1800000);
      await refresh(id);
    } catch {
      if (id === epoch) lock();
    }
  }
  onMount(() => {
    channel = new BroadcastChannel("identity");
    channel.onmessage = lock;
    window.addEventListener("offline", lock);
    void load();
    return () => {
      channel.close();
      window.removeEventListener("offline", lock);
      lock();
    };
  });
  async function refresh(id: number) {
    const options = { headers: { "X-CSRF": csrf } };
    const history = await cache.fetchQuery({
      queryKey: ["private", "audit", id],
      queryFn: ({ signal }) => admin.audit({}, { ...options, signal }),
      staleTime: 0,
    });
    if (id !== epoch) return;
    audit = history;
    const list: ReleasedBoard[] = [];
    for (let page = 1; ; page++) {
      const response = await cache.fetchQuery({
        queryKey: ["released", page],
        queryFn: ({ signal }) => admin.released({ page }, { signal }),
        staleTime: 0,
      });
      if (id !== epoch) return;
      list.push(...response.items);
      if (list.length >= response.total || !response.items.length) break;
    }
    items = list;
  }
  function select(e: Editorial) {
    reset();
    edit = e;
    if (e.boards.length === 1) board = create(BoardSchema, { ...e.boards[0] });
    note = e.state + " - version " + e.version;
  }
  async function run(action: string, item?: ReleasedBoard) {
    if (!csrf || busy) return;
    if (action !== "preview" && !reason.trim()) {
      note = "Enter a change reason first.";
      return;
    }
    const id = epoch;
    busy = true;
    const opts = { headers: { "X-CSRF": csrf } };
    const ref = {
      id: edit?.id ?? source?.id,
      version: edit?.version ?? source?.version,
      reason,
    };
    try {
      let result: Editorial | undefined;
      switch (action) {
        case "draft":
          result = (
            await admin.draft(
              { ...ref, board, key: window.crypto.randomUUID() },
              opts,
            )
          ).edit;
          break;
        case "preview":
          result = (await admin.previewImport({ csv }, opts)).edit;
          break;
        case "confirm":
          result = (
            await admin.confirmImport(
              { ...ref, key: window.crypto.randomUUID() },
              opts,
            )
          ).edit;
          break;
        case "review":
          result = (await admin.review(ref, opts)).edit;
          break;
        case "publish":
          result = (await admin.publish(ref, opts)).edit;
          break;
        case "archive":
          if (item)
            result = (
              await admin.archive(
                { id: item.id, version: item.version, reason },
                opts,
              )
            ).edit;
          break;
        case "account":
          await identity.setAccountStatus(
            { id: account, version, active, role, reason },
            opts,
          );
          break;
      }
      if (id !== epoch) return;
      if (result) select(result);
      else note = "Account updated";
      if (action === "publish" || action === "archive") {
        await cache.invalidateQueries({ queryKey: ["variant"] });
        await cache.invalidateQueries({ queryKey: ["released"] });
        const updates = new BroadcastChannel("catalogue");
        updates.postMessage("refresh");
        updates.close();
      }
      if (id === epoch) await refresh(id);
    } catch (e) {
      if (id !== epoch) return;
      const code = ConnectError.from(e).code;
      if (
        code === Code.PermissionDenied ||
        code === Code.Unauthenticated ||
        code === Code.Unavailable ||
        code === Code.Unknown
      ) {
        lock();
        return;
      }
      note =
        code === Code.Aborted
          ? "Version conflict. Reload the current record."
          : code === Code.ResourceExhausted
            ? "Import exceeds 500 rows or 2 MiB."
            : "Action refused. Check identity, sources, fields and revision.";
    } finally {
      busy = false;
    }
  }
</script>

<svelte:head><title>Catalogue administration | EdgeAtlas</title></svelte:head>
<section class="page">
  <a href={resolve("/account")}>Account</a> /
  <a href={resolve("/catalogue")}>Published catalogue</a>
  <h1>Catalogue administration</h1>
  <p role="status">{note}</p>
  {#if !csrf}<button onclick={load}>Check access</button>
  {:else}
    <fieldset disabled={busy}>
      <label>Change reason<input bind:value={reason} maxlength="500" /></label>
      <details open>
        <summary>Revision editor</summary>
        <button onclick={reset}>New draft</button>
        {#if !edit || (edit.state === "draft" && edit.boards.length === 1)}
          {#each Object.entries(groups) as [group, fields] (group)}
            <h3>{group}</h3>
            <div class="fields">
              {#each fields as key (key)}
                <label>
                  {key}
                  {#if options[key]}
                    <select bind:value={board[key]}>
                      <option value="">
                        Choose
                      </option>{#each options[key] as choice (choice)}<option>
                          {choice}
                        </option>{/each}
                    </select>
                  {:else}<input
                      bind:value={board[key]}
                      placeholder={key.endsWith("Date") ||
                      key === "retrieved" ||
                      key === "observed"
                        ? "YYYY-MM-DDThh:mm:ssZ"
                        : ""}
                    />{/if}
                </label>
              {/each}
            </div>
          {/each}
          <button onclick={() => run("draft")}>Save draft</button>
        {/if}
        {#if edit}
          {#each edit.issues as issue, i (i)}<p>{issue}</p>{/each}
          {#each edit.boards as row (row.model + row.maker)}
            <details>
              <summary>
                {row.maker} - {row.model}
                {row.otherValue ? "- Disputed ai.peak" : ""}
              </summary>
              {#each Object.entries(row) as [key, value] (key)}{#if value && !key.startsWith("$")}<p>
                    {key} - {value}
                  </p>{/if}{/each}
            </details>
          {/each}
          {#if edit.state === "draft"}<button onclick={() => run("review")}>
              Review saved revision
            </button>{/if}
          {#if edit.state === "reviewed"}<button onclick={() => run("publish")}>
              Publish reviewed revision
            </button>{/if}
          {#if edit.state === "preview"}<button onclick={() => run("confirm")}>
              Confirm import to drafts
            </button>{/if}
        {/if}
      </details>
      <details>
        <summary>Import CSV</summary>
        <label>
          CSV - up to 500 rows and 2 MiB<textarea bind:value={csv}></textarea>
        </label>
        <button onclick={() => run("preview")}>Preview import</button>
      </details>
      <details>
        <summary>Published variants</summary>
        {#each items as item (item.id)}
          <div>
            {item.board?.model} - v{item.version}
            <button
              onclick={() => {
                reset();
                source = item;
                board = create(
                  BoardSchema,
                  item.board ? { ...item.board } : {},
                );
                note = "Editing " + board.model;
              }}
            >
              Edit
            </button>
            <button onclick={() => run("archive", item)}>Archive</button>
          </div>
        {/each}
      </details>
      <details>
        <summary>Account access</summary>
        {#each audit?.accounts ?? [] as person (person.id)}<button
            onclick={() => {
              account = person.id;
              version = person.version;
              role = person.role;
              active = person.active;
            }}
          >
            {person.email} / {person.role} / {person.active
              ? "Active"
              : "Suspended"}
          </button>{/each}
        <label>Account UUID<input bind:value={account} /></label>
        <label>
          Current version<input type="number" min="1" bind:value={version} />
        </label>
        <label>
          Role<select bind:value={role}>
            <option>member</option><option>admin</option>
          </select>
        </label>
        <label><input type="checkbox" bind:checked={active} />Active</label>
        <button onclick={() => run("account")}>Apply account change</button>
      </details>
      <details>
        <summary>Revision history</summary>
        {#each audit?.history ?? [] as previous (previous.id + ":" + previous.version)}
          <button onclick={() => select(previous)}>
            {previous.boards[0]?.model ?? previous.id} - {previous.state} v{previous.version}
            - {previous.boards.length} rows
          </button>
        {/each}
      </details>
      <details>
        <summary>Audit trail</summary>
        {#each audit?.events ?? [] as entry, i (i)}
          <p>
            {entry.occurred} - {entry.actor} ? {entry.action} ? {entry.target} ? {entry.reason}
            - {entry.changes}
          </p>
        {/each}
      </details>
    </fieldset>
  {/if}
</section>

<style>
  section {
    overflow-wrap: anywhere;
  }
  fieldset {
    min-width: 0;
    border: 0;
    padding: 0;
  }
  .fields {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 240px), 1fr));
    gap: 0.75rem;
  }
  label {
    display: grid;
    gap: 0.3rem;
    min-width: 0;
  }
  summary,
  h3 {
    font-weight: 700;
    margin: 1rem 0;
  }
  summary {
    cursor: pointer;
  }
  input,
  select,
  textarea,
  button {
    font: inherit;
    padding: 0.6rem;
    border: 1px solid var(--line);
    border-radius: 0.4rem;
    min-width: 0;
    background: var(--paper);
    color: var(--ink);
  }
  textarea {
    min-height: 10rem;
  }
  button {
    background: var(--ink);
    color: var(--paper);
    margin: 0.5rem 0.5rem 0.5rem 0;
    max-width: 100%;
  }
  details {
    border-top: 1px solid var(--line);
    margin-top: 1rem;
  }
  p {
    margin: 0.6rem 0;
  }
  a {
    text-decoration: underline;
  }
</style>
