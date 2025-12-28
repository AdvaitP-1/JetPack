# Hello World Example

A minimal Jetpack project demonstrating basic configuration.

## Setup

### Prepare Rootfs

Since OCI pulling is not yet implemented, manually extract a rootfs:

```bash
mkdir rootfs

# Using Docker
docker pull alpine:3.20
docker create --name temp alpine:3.20
docker export temp | tar -C rootfs -xf -
docker rm temp
```

### Run

```bash
cd examples/hello-world
jetpack run
```

## Configuration

The jetpack.yaml demonstrates:
- Basic project setup
- Dir mode rootfs
- Bind mount for code
- Resource limits
- Namespace isolation

## Expected Output

```
Running project: hello-world
Instance started: <id>
hello world
```
