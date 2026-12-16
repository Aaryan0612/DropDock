# Self-hosting applications and websites on the HP

**Version:** 1.0.0  
**Status:** Guidance / separate home-server workstream  
**Updated:** 2026-12-16

## 1. Can the HP replace Vercel or Railway?

For small personal projects and lightweight services, yes. The HP can run websites, APIs, databases and background workers locally. A browser or another device can reach them over the home LAN or Tailscale. This is self-hosting: your computer provides the compute, storage and uptime.

It is not automatically a drop-in replacement for managed platforms. Vercel/Railway provide managed public ingress, TLS, deployment workflows, logs, scaling and operational infrastructure. On the HP, you own patching, deployment, backup, uptime, networking and incident recovery.

## 2. Suggested separation of concerns

Keep DropDock as a storage product. Host other projects as separate services, preferably as independently managed containers or systemd services.

```text
HP / Zorin OS
|
+-- DropDock service       -> private storage interface only
|
+-- Caddy / reverse proxy  -> only if/when public web hosting is approved
|
+-- Personal web apps      -> separate containers/services
|
+-- API / databases        -> separate services and credentials
|
+-- /srv/storage           -> user files, not application root filesystem
|
+-- NVMe                   -> OS, binaries, container layers, databases,
                              logs and DropDock local state
```

Do not put public application code, container runtime data, database files or log databases inside the DropDock user-file root unless a separate reviewed design explicitly requires it. Do not give public web apps access to DropDock's storage API or owner credentials.

## 3. Private hosting versus public hosting

### Private / personal access

- Access a development app from your Mac or Windows desktop on the home network.
- Access private dashboards and prototypes from college over Tailscale.
- Keep DropDock and Samba private to trusted devices.
- Tailscale Serve can be considered for HTTPS access within the tailnet; do not enable Funnel for DropDock.

### Public Internet access

A public website requires a deliberate ingress design. Before attempting it, verify:

1. Whether the ISP gives the home connection a reachable public IPv4 address, public IPv6, or CGNAT-shared IPv4.
2. Whether the ISP permits hosting and inbound connections.
3. Whether a domain and DNS records are available.
4. How HTTPS certificates, reverse-proxy routing, rate limiting and firewalling will work.
5. Whether a tunnel or small VPS is needed because inbound access is impossible or undesirable.
6. How the server will be patched, monitored, backed up and recovered.

Do not solve CGNAT or access problems by opening random ports. Do not expose SMB, SSH, DropDock administration or storage-management endpoints publicly. Public apps must be isolated from private storage and administrative services.

## 4. Hardware expectations

The observed HP hardware is modest: Ryzen 3 3250U (2C/4T), 8 GB RAM and a 1 TB HDD for data. It is suitable for light personal services and low-traffic projects, not a high-availability production environment or heavy concurrent workloads.

- Avoid large local LLM inference and memory-heavy multi-container stacks on this machine.
- Keep concurrency, memory and CPU limits conservative.
- Prefer NVMe for application binaries, container layers, database files and frequently accessed metadata.
- Use the HDD for bulk user data and media.
- Monitor temperatures, free disk space, SMART health, memory pressure and swap.
- The HP must remain powered, awake and online. Lid-closed server mode must be tested for thermals before unattended use.
- A single HDD is not a backup. Maintain an independent backup and perform restore drills.

## 5. What belongs in DropDock?

DropDock may later show a read-only list of approved companion services, their health and links to their local dashboards. It must not become a general PaaS, Docker control panel or arbitrary command executor in v1.

Hosting personal websites is a separate workstream. First make DropDock's storage path safe and reliable; then design the HP's general hosting stack independently.
