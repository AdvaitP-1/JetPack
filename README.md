# Jetpack

I'm a junior developer trying to build a lightweight version of Docker using Go. This is still a work in progress - lots of stuff is missing or broken, but the basic idea is working.

The goal is to run isolated workloads locally without needing a Docker daemon. Instead of building container images over and over during development, Jetpack bind-mounts your code directly into an isolated environment so changes show up immediately. It uses Linux namespaces and cgroups on Linux, and on macOS it runs everything in a Linux VM using Lima.

## What Actually Works

**Linux (native):**
- Process isolation using namespaces (PID, mount, UTS, IPC, network)
- Resource limits via cgroups v2 (CPU, memory, process count)
- Basic GPU detection for NVIDIA (just sets CUDA_VISIBLE_DEVICES, no hard limits)
- Rootfs from local directories or manually extracted OCI images

**macOS (via VM):**
- Uses Lima to run a Linux VM
- Projects execute in the VM and keep running in the background
- File sharing works automatically through Lima's VirtioFS
- Desktop app can start/stop the VM automatically

**CLI:**
- `jetpack init` - creates a template jetpack.yaml
- `jetpack run` - runs a project
- `jetpack ps` - lists running instances
- `jetpack stop <id>` - stops an instance
- `jetpack ps` - wait, that's a typo. `jetpack ps` lists instances.

**Desktop UI:**
- Shows recent projects
- Can run/stop projects
- View logs and instance details
- VM status and controls

## What's Missing or Broken

**OCI Image Pulling:**
- Not implemented at all. You have to manually extract Docker images if you want to use them.
- Something like: `docker export $(docker create alpine:3.20) | tar -C ./rootfs -xf -`

**Networking:**
- Only basic network namespace isolation. No port forwarding, no bridge networks, no fancy stuff.
- You can either share the host network or isolate it completely. That's it.

**GPU Support:**
- On Linux, it can detect NVIDIA GPUs and set CUDA_VISIBLE_DEVICES, but that's about it.
- No hard GPU memory limits (the kernel doesn't really support that anyway)
- On macOS, Apple GPUs aren't supported at all. The APIs just don't expose per-process quotas.

**Windows:**
- Not implemented. There's a stub that just returns an error.
- The architecture could support it later with Windows Containers or WSL2, but I haven't done it.

**Other Stuff:**
- No secrets management (interface exists but it's a no-op)
- No registry credentials (interface exists but it's anonymous only)
- No multi-node scheduling (interface exists but it's local-only)
- No plugin system (interfaces exist but nothing actually uses them)
- The daemon (jetpackd) exists but isn't really used properly yet

## How It Works

### Architecture

There's a control plane that runs on your host (the CLI or desktop app) and a data plane that runs on Linux (either natively or in a VM). The control plane loads your `jetpack.yaml`, figures out which backend to use, and manages state. The data plane actually runs the isolated processes.

All backends implement the same interface:

```go
type ExecutionBackend interface {
    Build(ctx context.Context, project *Project) (*BuildArtifact, error)
    Run(ctx context.Context, runSpec *RunSpec) (*Instance, error)
    Stop(ctx context.Context, instanceID InstanceID, options StopOptions) error
    GetStats(ctx context.Context, instanceID InstanceID) (*Stats, error)
    List(ctx context.Context) ([]*Instance, error)
    Close() error
}
```

This lets the control plane work the same way regardless of whether it's running on Linux directly or through a VM on macOS.

### Linux Native Backend

On Linux, it uses kernel namespaces directly. When you run a project, it:

1. Creates new namespaces (PID, mount, UTS, IPC, optionally network)
2. Sets up a mount namespace with your rootfs and bind mounts
3. Creates a cgroup for resource limits
4. Runs your process inside all of that

The namespace creation uses `clone()` flags via `SysProcAttr.Cloneflags`. The mount namespace setup is a bit involved - it makes the root mount private, bind mounts the rootfs, applies your custom mounts, mounts /proc if needed, then uses `pivot_root` (or `chroot` as fallback).

Cgroups are created at `/sys/fs/cgroup/jetpack/<instance-id>/` and limits are written directly to the cgroup files:
- `cpu.max` for CPU limits (quota/period format)
- `memory.max` for memory limits (bytes)
- `pids.max` for process count limits

The process gets attached by writing its PID to `cgroup.procs`. Cleanup uses `cgroup.kill` to terminate everything before removing the cgroup.

### macOS VM Backend

macOS can't use Linux namespaces, so everything runs in a Linux VM. I'm using Lima because it handles all the VM management stuff and file sharing.

The flow is:
```
Desktop App → VMLinuxBackend → LimaController → lima CLI → Lima VM → Linux namespaces → Your workload
```

Lima automatically mounts your home directory at the same path in the VM, so `/Users/you/project` on macOS is also `/Users/you/project` in the VM. This makes paths consistent.

The VM runs independently - when you start a project, it executes in the VM and keeps running even if you close the desktop app. The desktop app can start/stop the VM automatically when it opens/closes.

I considered building directly on Virtualization.framework, but that would mean building custom Linux kernels, setting up an init system, implementing file sharing, configuring networking... Lima already does all of that and it's proven. The trade-off is requiring Lima as an external dependency, but it's documented and explicit.

### GPU Support (Linux Only)

On Linux with NVIDIA GPUs, it detects them by checking for `/dev/nvidia0` and the `nvidia-smi` command. It sets `CUDA_VISIBLE_DEVICES` to control which GPUs are visible to your process, and can query `nvidia-smi` for telemetry (utilization, memory usage, device names).

But that's all best-effort. There are no hard GPU memory quotas because the kernel/drivers don't really support that. It's just device selection and point-in-time stats, not enforced limits.

On macOS, Apple's GPU APIs don't expose per-process quotas, so GPU limiting isn't supported at all.

## Configuration

Projects are configured with a `jetpack.yaml` file:

```yaml
name: "my-project"

rootfs:
  mode: "oci" | "dir"
  image: "alpine:3.20"    # if mode: oci (but pulling isn't implemented, so extract manually)
  dir: "./rootfs"         # if mode: dir

workdir: "/app"

cmd: ["sh", "-c", "echo hello"]

env:
  KEY: "VALUE"

mounts:
  - type: "bind"
    src: "./"
    dst: "/app"
    readonly: false

isolation:
  pid: true      # PID namespace
  mount: true    # Mount namespace
  uts: true      # UTS namespace
  ipc: true      # IPC namespace
  net: false     # Network namespace (false = share host network)

resources:
  cpuCores: 2.0        # 2.0 = 2 full cores
  memoryMax: "8G"      # 8 gigabytes
  pidsMax: 512         # max 512 processes

gpu:
  enable: false
  vendor: "nvidia"
  visibleDevices: ["0"]
  requireGpu: false
```

**Rootfs modes:**
- `oci`: Should pull and unpack OCI images, but that's not implemented. You have to manually extract them. They get cached at `~/.jetpack/cache/rootfs/<digest>/` if you do it right.
- `dir`: Uses a local directory as the rootfs. No caching, just uses whatever is in that directory.

**Resource limits:**
- CPU: Floating-point cores (2.0 = 2 full cores, 0.5 = half a core). Gets translated to cgroups v2 `cpu.max` format (quota/period, with 100ms period).
- Memory: Human-readable like "8G", "512M", "4096K". Parsed to bytes and written to `memory.max`. Hard limit - process gets killed if exceeded.
- PIDs: Integer limit on process count. Prevents fork bombs. Written to `pids.max`.

## Storage

Everything goes under `~/.jetpack/`:

```
~/.jetpack/
├── cache/
│   └── rootfs/
│       └── <digest>/              # Cached rootfs (if you manually extract images)
├── state/
│   ├── instances/
│   │   └── <instance-id>.json    # Instance metadata
│   └── recent_projects.json       # Recent projects for desktop UI
├── logs/
│   ├── <instance-id>.stdout.log
│   └── <instance-id>.stderr.log
└── vm/                            # macOS only (Lima manages its own state)
```

Instance state is just JSON files with metadata like ID, project name, state, PID, timestamps, etc.

## Building

**Prerequisites:**
- Go 1.23 or later
- For desktop app: Wails v2 (`go install github.com/wailsapp/wails/v2/cmd/wails@latest`)
- For macOS: Lima (`brew install lima`)

**Build commands:**
```bash
# CLI tool
make build-cli
# Output: bin/jetpack

# Desktop app
cd cmd/jetpack-desktop
wails build
# Output: build/bin/Jetpack.app

# Linux daemon (on Linux only)
make build-daemon
# Output: bin/jetpackd
```

**Running:**
```bash
./bin/jetpack init          # Generate template config
./bin/jetpack run           # Run project
./bin/jetpack ps            # List instances
./bin/jetpack stop <id>     # Stop instance
```

For the desktop app, just open `cmd/jetpack-desktop/build/bin/Jetpack.app`.

## Code Structure

```
/cmd                           # Binary entry points
  /jetpack                     # CLI (all platforms)
  /jetpackd                    # Daemon (Linux only, not really used yet)
  /jetpack-desktop             # Desktop UI (Wails + Svelte)

/internal
  /app
    /cli                       # CLI command implementations
    /controlplane              # Host-side orchestration
    /composition               # Dependency injection wiring
  /domain                      # Platform-agnostic models
    /project                   # Configuration types
    /instance                  # Instance lifecycle
    /backend                   # Backend interface
    /resources, /scheduler, etc.  # Interfaces for future stuff
  /platform                    # Platform-specific implementations
    /detect                    # Capability detection
    /linux                     # Linux native backend
      /container               # Namespace isolation
      /cgroups                 # Cgroups v2 manager
      /nvidia                  # GPU detection
      /rootfs                  # OCI/dir rootfs handling
    /darwin                    # macOS VM backend
      /vm                      # Lima controller
    /windows                   # Windows stub (just returns errors)
  /storage                     # Persistence
    /paths                     # Filesystem layout
    /state                     # Instance metadata
    /logs                      # Log management
  /observability
    /logging                   # Structured logging
```

Platform-specific code uses build tags (`//go:build linux`) so Linux code doesn't compile on macOS and vice versa.

## Why I Built It This Way

**Why direct namespaces instead of Docker?**
Docker is huge and does a lot. I wanted something focused on fast local development with minimal overhead. Direct namespace control means no daemon, direct process management, lower memory footprint, faster startup, and bind mounts that avoid copies.

**Why Lima on macOS?**
macOS fundamentally can't do Linux namespaces. The options were: run a VM with Docker in it (like Docker Desktop), run a VM and execute directly (Lima), or fake it. I went with Lima because the VM is required anyway, Lima handles all the VM stuff cleanly, VirtioFS gives good file performance, and direct execution is simpler than Docker-in-VM. The trade-off is requiring Lima as a dependency, but it's explicit.

**Why not full OCI support?**
OCI image pulling and building is complex and requires a lot of dependencies. For local development, you can manually prepare images once, multiple projects can share rootfs, and dir mode works for many cases. I can add it later without breaking changes. The MVP focuses on the execution environment, not image management.

## What I'm Working On

The MVP is functional but incomplete. The core isolation works on Linux, the VM integration works on macOS, and the desktop UI can manage projects. But there's a lot missing:

- OCI image pulling (probably using go-containerregistry)
- Better networking (port forwarding, bridge networks)
- Windows support (using Windows Containers or WSL2)
- Actually using the daemon properly (right now it's mostly unused)
- Secrets management (interfaces exist but need real implementations)
- Registry credentials (same)
- Multi-node scheduling (same)
- Plugin system (interfaces exist but nothing uses them)

The architecture is designed to be extensible, but most of the "future" stuff is just stubs right now.

## Development

**Testing:**
```bash
go test ./...
```

Integration tests require Linux and are tagged:
```bash
go test -tags=integration ./...
```

**Linting:**
```bash
golangci-lint run
```

**Building the desktop app:**
```bash
cd cmd/jetpack-desktop/frontend
npm install
npm run build

cd ..
wails build -platform darwin/arm64
```

Output: `build/bin/Jetpack.app`

To create a DMG:
```bash
hdiutil create -volname "Jetpack" \
               -srcfolder build/bin \
               -ov -format UDZO \
               Jetpack.dmg
```

## Current Status

This is a work in progress. The basic idea works - you can run isolated workloads on Linux natively and on macOS through a VM. The desktop UI can manage projects and the CLI has basic commands. But lots of features are missing, some things are broken, and the code probably has bugs I haven't found yet.

If you want to try it, go ahead, but expect things to not work sometimes. If you find bugs or have ideas, feel free to open issues or send PRs. I'm still learning, so the code might not be perfect, but I'm trying to make it better.