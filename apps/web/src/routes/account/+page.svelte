<script lang="ts">
  import { onMount } from "svelte";
  import { resolve } from "$app/paths";
  import { useQueryClient } from "@tanstack/svelte-query";
  import { Code, ConnectError } from "@connectrpc/connect";
  import { clients } from "$lib/api/client";
  import { clearPrivateData } from "$lib/queries/variants";
  import type { SafeUser } from "$lib/generated/edgeatlas/v1/foundation_pb";
  const api = clients().identity;
  const cache = useQueryClient();
  let user = $state<SafeUser>();
  let email = $state(""),
    password = $state(""),
    token = $state(""),
    theme = $state("light"),
    replacement = $state("");
  let csrf = $state(""),
    message = $state(""),
    busy = $state(false);
  let generation = 0;
  let back = $state<"/" | "/explore" | "/find">("/");
  let timer: ReturnType<typeof setTimeout>;
  let channel: BroadcastChannel;
  async function refresh() {
    const id = ++generation;
    clearTimeout(timer);
    user = undefined;
    csrf = "";
    await clearPrivateData(cache);
    if (id !== generation) return;
    try {
      const data = await cache.fetchQuery({
        queryKey: ["private", "identity", id],
        queryFn: ({ signal }) => api.currentUser({}, { signal }),
        staleTime: 0,
      });
      if (id !== generation) return;
      user = data.user;
      csrf = data.csrf;
      theme = user?.theme || "light";
      if (user?.theme) document.documentElement.dataset.theme = user.theme;
      if (user)
        timer = setTimeout(() => {
          generation++;
          user = undefined;
          csrf = "";
          void clearPrivateData(cache);
          message = "Check your session to continue.";
        }, 1800000);
    } catch {
      if (id === generation)
        message = "Account unavailable. Check the connection and retry.";
    }
  }
  onMount(() => {
    const path = new URLSearchParams(location.search).get("return");
    if (path === "/find" || path === "/explore") back = path;
    channel = new BroadcastChannel("identity");
    channel.onmessage = () => {
      email = password = token = replacement = "";
      void refresh();
    };
    const check = () => {
      if (!busy) void refresh();
    };
    window.addEventListener("focus", check);
    window.addEventListener("offline", check);
    void refresh();
    return () => {
      generation++;
      clearTimeout(timer);
      channel.close();
      window.removeEventListener("focus", check);
      window.removeEventListener("offline", check);
      void clearPrivateData(cache);
    };
  });
  async function act(action: string) {
    if (busy || !csrf) return;
    busy = true;
    message = "";
    const opts = { headers: { "X-CSRF": csrf } };
    const id = ++generation;
    try {
      let note = "Done.";
      switch (action) {
        case "register":
          await api.register({ email, password }, opts);
          note = "Check your mailbox for a verification code.";
          break;
        case "verify":
          await api.verify({ token }, opts);
          note = "Verified. Sign in to continue.";
          break;
        case "login":
          await api.signIn({ email, password }, opts);
          break;
        case "logout":
          await api.signOut({}, opts);
          break;
        case "request":
          await api.requestReset({ email }, opts);
          note = "If eligible, a reset code will arrive.";
          break;
        case "reset":
          await api.completeReset({ token, password }, opts);
          note = "Password reset. Sign in again.";
          break;
        case "change":
          await api.updateSettings(
            { currentPassword: password, newPassword: replacement },
            opts,
          );
          note = "Password changed. Sign in again.";
          break;
        case "save":
          await api.updateSettings({ theme }, opts);
          note = "Preference saved.";
          break;
        case "revoke":
          await api.revokeSessions({}, opts);
          break;
      }
      if (id === generation) {
        message = note;
        email = "";
        channel.postMessage("refresh");
      }
    } catch (e) {
      if (id === generation)
        message =
          ConnectError.from(e).code === Code.ResourceExhausted
            ? "Too many attempts. Retry in 15 minutes."
            : "Request failed. Check credentials, code or session.";
    } finally {
      password = token = replacement = "";
      busy = false;
      if (id === generation) await refresh();
    }
  }
</script>

<svelte:head><title>Account | EdgeAtlas</title></svelte:head>
<section class="wrap">
  <a href={resolve(back)}>Return to boards</a>
  <h1>Account</h1>
  <p role="status">{message}</p>
  {#if !csrf}<button onclick={() => refresh()}>Check session</button>
  {:else}
    <fieldset disabled={busy}>
      {#if user}
        <h2>{user.email}</h2>
        {#if user.role === "admin"}<a href={resolve("/admin")}>
            Catalogue administration
          </a>{/if}
        <label>
          Preferred theme<select bind:value={theme}>
            <option>light</option><option>dark</option>
          </select>
        </label>
        <button onclick={() => act("save")}>Save preference</button>
        <label>
          Current password<input
            type="password"
            autocomplete="current-password"
            bind:value={password}
          />
        </label>
        <label>
          New password<input
            type="password"
            autocomplete="new-password"
            bind:value={replacement}
          />
        </label>
        <button onclick={() => act("change")}>Change password</button>
        <button onclick={() => act("logout")}>Sign out</button>
        <button onclick={() => act("revoke")}>Sign out everywhere</button>
      {:else}
        <label>
          Email<input type="email" autocomplete="username" bind:value={email} />
        </label>
        <label>
          Password (12 or more characters for new passwords)<input
            type="password"
            bind:value={password}
          />
        </label>
        <button onclick={() => act("login")}>Sign in</button>
        <button onclick={() => act("register")}>Register</button>
        <button onclick={() => act("request")}>Request password reset</button>
        <label>
          Email code<input autocomplete="one-time-code" bind:value={token} />
        </label>
        <button onclick={() => act("verify")}>Verify email</button>
        <button onclick={() => act("reset")}>Reset using password above</button>
      {/if}
    </fieldset>
  {/if}
</section>

<style>
  section {
    padding-block: 3rem;
    max-width: 34rem;
  }
  fieldset {
    display: grid;
    gap: 1rem;
    border: 0;
    padding: 0;
    min-width: 0;
  }
  label {
    display: grid;
    gap: 0.5rem;
  }
  input,
  select,
  button {
    padding: 0.8rem;
    font: inherit;
    color: inherit;
    background: var(--paper);
    border: 1px solid currentColor;
    border-radius: 0.5rem;
  }
  button:hover {
    text-decoration: underline;
  }
  h2 {
    overflow-wrap: anywhere;
  }
</style>
