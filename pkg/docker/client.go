package docker

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	dockerclient "github.com/moby/moby/client"
)

var (
	dockerClient *dockerclient.Client
	clientOnce   sync.Once
	clientErr    error
)

// GetClient returns a Docker SDK client as a lazy singleton.
// The SDK ignores the active Docker context, so when DOCKER_HOST is unset the
// context endpoint is used. This covers Colima, OrbStack, and rootless setups.
func GetClient() (*dockerclient.Client, error) {
	clientOnce.Do(func() {
		opts := []dockerclient.Opt{dockerclient.FromEnv}
		if host := contextHost(); host != "" {
			opts = append(opts, dockerclient.WithHost(host))
		}
		dockerClient, clientErr = dockerclient.New(opts...)
	})
	return dockerClient, clientErr
}

// Ping verifies that the Docker daemon is reachable.
func Ping(ctx context.Context) error {
	cli, err := GetClient()
	if err != nil {
		return fmt.Errorf("failed to create Docker client: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if _, err := cli.Ping(ctx, dockerclient.PingOptions{}); err != nil {
		return fmt.Errorf("cannot reach Docker at %s: %w", cli.DaemonHost(), err)
	}
	return nil
}

// contextHost returns the active Docker context endpoint, or "" when
// DOCKER_HOST is set or no context can be inspected.
func contextHost() string {
	if os.Getenv(dockerclient.EnvOverrideHost) != "" {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "docker", "context", "inspect", "--format", "{{.Endpoints.docker.Host}}").Output()
	if err != nil {
		return ""
	}
	host := strings.TrimSpace(string(out))
	if !strings.Contains(host, "://") {
		return ""
	}
	return host
}
