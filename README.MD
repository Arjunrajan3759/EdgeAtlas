> **Development update, 23 December 2026** P0 through [P7](docs/evidence/P7.md) passed locally (74%). See [setup](docs/development/SETUP.md), [commands](docs/development/COMMANDS.md) and [progress](docs/development/PROGRESS.md). The original planning baseline follows.

# EdgeAtlas

**Find an Edge AI board that fits the job.** EdgeAtlas will let a student or engineer search hardware, check host requirements, compare two to four products and see why a recommendation qualifies. Specifications and prices carry dates and source links.

**Current state — planning kit, v1.0 target.** No application code, deployments or executed test results are included. The product baseline P0.1 is complete. The first open gate is P0, covering the remaining design work and its review. Reported implementation progress starts at 0%.

## Start here

1. **Install the documents.** Extract EdgeAtlas-Handoff.zip at the repository root. It already contains the four root documents and the two populated directories. If using the six separate downloads, extract PHASES.zip and TESTS.zip at the same root. Each includes its own directory. Rename the standalone AGENTS.MD to AGENTS.md, preserving the lowercase extension in Git for case-sensitive systems. Use one copy only. Keep README.MD, SPECS.MD and ARCH.MD uppercase.
2. **Open the repository root in Codex.** Start a fresh session so project instructions are loaded. If a repository already contains its own instructions, merge them deliberately without overwriting existing work. See [Codex instruction discovery](https://developers.openai.com/codex/guides/agents-md/).
3. **Authorize the design review.** The following prompt completes the remaining planning work without authorizing implementation.

   > Read AGENTS.md, README.MD, SPECS.MD, ARCH.MD, PHASES/PHASES-0.MD and TESTS/TESTS-0.MD. Treat P0.1 as the baseline. Complete the remaining P0 design documents and run its review checks. Record evidence and unresolved assumptions. Stop after P0. No application code, provisioning or external actions.
4. **When ready to build**, give Codex a single phase number or an explicit range. For example:

   > Implement P1 only after verifying P0 passed. Follow the paired phase and test files. Perform the engineering and verification yourself, repair failures, document real evidence and stop at the P1 gate. Do not push or deploy.

There are no install or run commands for an application yet. P1 must add verified prerequisites, setup, development, testing and shutdown commands. P10 must demonstrate that a new operator can follow them without source edits.

## What the product will do

- Visitors browse a verified catalogue, inspect evidence, compare hardware, rank eligible devices and request a PDF.
- Members get private bookmarks, projects, saved comparisons, preferences and replayable recommendation history.
- Administrators curate manufacturer data, review changes, confirm imports, maintain accounts and inspect an audit trail.
- A low price cannot override a failed requirement. If the only available power figure is typical draw, a strict maximum is unverified. EdgeAtlas must show that gap.

## Design at a glance

| Part | Choice |
|---|---|
| Browser | Svelte 5, SvelteKit static output, TypeScript, TanStack Svelte Query |
| API | Go, ConnectRPC, Protocol Buffers, Buf and server-side validation |
| Durable data | PostgreSQL, pgxpool, sqlc and Goose |
| Sessions and slow tasks | Redis, Asynq and a separate Go worker |
| Deployment | Docker Compose, Caddy and one Oracle Cloud Always Free ARM64 VM if available |
| Local development | Linux AMD64 or WSL2 with a portable Compose configuration |

See [SPECS.MD](SPECS.MD) for product behavior, the hardware dictionary and scoring rules. See [ARCH.MD](ARCH.MD) for components, diagrams, RPC boundaries, data ownership, security, deployment and recovery. [AGENTS.md](AGENTS.md) governs Codex work and evidence.

## Phase index

Each implementation brief has exactly one acceptance plan. Weights are planning estimates. The last column is earned only when the corresponding gate and all previous gates pass. It does not represent work already done.

| Phase | Outcome | Test plan | Weight | Through gate |
|---|---|---|---:|---:|
| [P0](PHASES/PHASES-0.MD) | Planning and design review | [6 checks](TESTS/TESTS-0.MD) | 5% | 5% |
| [P1](PHASES/PHASES-1.MD) | Portable repository and development environment | [5 checks](TESTS/TESTS-1.MD) | 7% | 12% |
| [P2](PHASES/PHASES-2.MD) | PostgreSQL schema and data access | [6 checks](TESTS/TESTS-2.MD) | 10% | 22% |
| [P3](PHASES/PHASES-3.MD) | ConnectRPC and Go service foundation | [6 checks](TESTS/TESTS-3.MD) | 8% | 30% |
| [P4](PHASES/PHASES-4.MD) | Frontend foundation and design system | [5 checks](TESTS/TESTS-4.MD) | 10% | 40% |
| [P5](PHASES/PHASES-5.MD) | Accounts, sessions and access controls | [6 checks](TESTS/TESTS-5.MD) | 10% | 50% |
| [P6](PHASES/PHASES-6.MD) | Catalogue, evidence and administration | [6 checks](TESTS/TESTS-6.MD) | 12% | 62% |
| [P7](PHASES/PHASES-7.MD) | Discovery and comparison | [6 checks](TESTS/TESTS-7.MD) | 12% | 74% |
| [P8](PHASES/PHASES-8.MD) | Recommendation engine and explanations | [7 checks](TESTS/TESTS-8.MD) | 10% | 84% |
| [P9](PHASES/PHASES-9.MD) | Workspace and background processing | [7 checks](TESTS/TESTS-9.MD) | 7% | 91% |
| [P10](PHASES/PHASES-10.MD) | Release verification and operator handoff | [7 checks](TESTS/TESTS-10.MD) | 6% | 97% |
| [P11](PHASES/PHASES-11.MD) | Oracle deployment and production verification | [7 checks](TESTS/TESTS-11.MD) | 3% | 100% |

## Who does what

| Role | Responsibility |
|---|---|
| Project lead | Defines priorities, approves material changes and decides when implementation starts. No manual coding expected. |
| Codex | Plans details, implements authorized phases, writes and runs tests, repairs issues and records results. |
| Hosting operator | Controls cloud account, budget, DNS, live credentials, deployment, backups and recovery. |

## How a gate works

A plan describes what must be proved. A report in docs/evidence/ records what actually happened. PASS requires every mandatory check and relevant regression to pass. FAIL means an observed failure. BLOCKED means a necessary resource is unavailable. NOT RUN means execution has not been attempted. Only PASS opens the next phase within the scope authorized by the owner.

The two ZIP files contain 12 phase briefs and 12 test plans with **74 required checks**. They are human-readable specifications. Codex builds the corresponding automated suites and performs the needed inspections during implementation. P10 proves a release candidate can be handed off. P11 requires real operator evidence from the hosted service.

## Open external decisions

- The original academic proposal used PHP and MySQL. This plan adopts Go and PostgreSQL. Confirm the course permits the change before treating it as academically approved.
- Oracle Always Free is a ₹0 target, subject to eligibility, available capacity and current quotas. Nothing has been provisioned. A local demonstration does not prove public hosting. DNS, sender account, recovery storage and provider access belong to the hosting operator.
- P0.1 is incorporated in these documents. Initial source examples for identity and compatibility review include [Raspberry Pi AI HAT+](https://www.raspberrypi.com/products/ai-hat/), [Hailo-8 M.2](https://hailo.ai/products/ai-accelerators/hailo-8-m2-ai-acceleration-module/) and [NVIDIA Jetson](https://developer.nvidia.com/embedded/faq). Verify current claims when collecting the launch catalogue.
