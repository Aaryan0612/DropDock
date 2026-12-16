# DropDock device topology and product boundaries

**Version:** 1.0.0  
**Status:** Confirmed user context; implementation boundaries proposed for MVP  
**Updated:** 2026-12-16

This document records the user's actual three-device arrangement. It replaces any assumption that the HP is a daily desktop or that DropDock should unify all computers into one virtual workstation.

## 1. Device roles

| Device | Role | DropDock responsibility |
|---|---|---|
| MacBook Air M4 | Primary workstation | Main DropDock client through a browser in v0.1; primary source and destination for files. |
| Windows desktop | Secondary compute workstation | Optional second browser client for accessing the same storage. It runs Windows-native and compute-heavy workloads independently. |
| HP 15s-gr0xxx, Zorin OS 18.1 | Always-on-when-needed storage/server machine | Runs the lightweight DropDock storage service and exposes only the dedicated storage root. |

The HP is not intended to be the user's everyday desktop. Keep its idle CPU/RAM footprint low. Its observed hardware is Ryzen 3 3250U (2 cores / 4 threads), 8 GB installed RAM, 250 GB NVMe system disk and 1 TB Toshiba HDD mounted at `/srv/storage`. Re-check these facts on the real HP before deployment.

## 2. Intended topology

```text
                 PRIVATE TAILSCALE NETWORK
        (LAN path when available; tailnet path away)

  MacBook Air M4                            Windows desktop
  Primary workstation                       Secondary compute
  Safari / Chrome                           Edge / Chrome
        |                                          |
        +---------------- HTTPS -------------------+
                           |
                           v
                HP — Zorin OS storage server
                DropDock service + web UI
                           |
              +------------+-------------+
              |                          |
        /srv/storage                HP NVMe system disk
        Toshiba 1 TB HDD             app, config, logs,
        user files                   local state/database
              |
              +---- Existing Samba SMB3 share
                    (ordinary Finder / Explorer access)
```

DropDock is a storage and transfer product. It is not a computer-sharing product.

**Tailscale access requirement:** Both the MacBook Air M4 and Windows desktop clients **must be connected to the same Tailscale network (tailnet)** to access DropDock through Tailscale Serve. The HP DropDock HTTP service remains bound to loopback (`127.0.0.1`) and **does not permit unrestricted LAN access** (no direct LAN listener or public listener).

## 3. Product responsibilities

### DropDock owns

- Storage browsing within one explicitly configured storage root.
- Authenticated upload, download and folder creation.
- Managed transfer progress, integrity, conflict handling and recovery.
- Device/session identity, storage health and DropDock activity.
- Safe installation and operation of its own unprivileged service, only after approval.

### Existing infrastructure remains separate

- **Samba:** ordinary Finder/Explorer network-drive access. SMB writes are not silently intercepted, compressed, or represented as managed DropDock jobs.
- **Tailscale:** private connectivity between the user's devices. It does not replace DropDock application authentication and authorization.
- **RustDesk:** optional external remote-desktop administration tool. DropDock may document a launch shortcut later, but must not implement remote desktop or arbitrary shell control.
- **TwinDesk / KVM:** optional workstation interaction. Not a DropDock dependency or feature.
- **Windows compute:** workloads run natively on Windows. DropDock does not pool RAM/CPU/GPU across devices.

## 4. First client model

Recommended MVP: web-first. The HP serves one authenticated web application. The Mac and Windows desktop access it through supported browsers. Do not build two native desktop applications before the web workflow is proven.

A browser-based client is sufficient for the first storage workflow: browse, upload, download, create folders, show storage capacity and report honest transfer status. Browser limitations must be measured on Safari and Chrome/Edge. A native client can be proposed later only for a demonstrated limitation such as robust background transfer, deep Finder integration or OS-level notifications.

## 5. Non-goals

DropDock will not:

- Share one mouse/keyboard across Mac and Windows.
- Stream desktops, migrate windows or extend virtual displays.
- Combine memory or compute resources between computers.
- Implement a general-purpose remote desktop, SSH terminal or arbitrary command runner.
- Become a public cloud provider, PaaS, general container manager or replacement for Vercel/Railway in its first release.

Those concerns belong to hardware KVM, TwinDesk/Deskflow-like software, RustDesk/SSH, or separate home-server infrastructure.

## 6. Operating assumptions

- HP must be powered, awake, connected and have the expected HDD mounted for storage to be available.
- The HP is a single-disk storage endpoint, not redundant storage. A separate backup and tested restore are required before the user relies on it for irreplaceable files.
- Keep user data under `/srv/storage`. Keep the application, logs, database and temporary state on the NVMe system disk.
- No public SMB, no public DropDock listener, no router port-forwarding and no Tailscale Funnel for the storage UI.
