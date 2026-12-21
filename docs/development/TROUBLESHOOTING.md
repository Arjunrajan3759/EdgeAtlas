# Recovery

- If Docker is missing in PowerShell, enter Ubuntu. Check docker info and systemctl status docker. Keep Windows paths quoted. For slow mounted installs use a native Linux checkout.
- Missing DB_PASSWORD prevents startup. Use init for a new workspace. Recover existing credentials from the owner's secure store when reusing volumes. Changing the init password cannot rotate an existing cluster.
- Invalid DB_ADDR or REDIS_ADDR requires host:port. Restore the template endpoints and recreate services. Inspect status and logs. Readiness needs both dependencies, liveness only needs the process.
- For port collisions override HTTP_PORT. Keep COMPOSE_PROJECT_NAME unchanged for the life of a stack. Never use down -v to troubleshoot.
- A frozen lock mismatch requires reconciling the pinned manifest and regenerating with the pinned pnpm version. Keep strict peer checks. A cross-build only verifies build compatibility.
