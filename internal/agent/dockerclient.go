package agent

import (
	"context"
	"io"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/image"
	"github.com/moby/moby/api/types/network"
	"github.com/moby/moby/api/types/system"
	"github.com/moby/moby/client"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
)

// dockerClient is the Agent's one point of contact with the Docker Engine SDK
// (github.com/moby/moby/client). Every call the Agent makes goes through a
// method here, and each method has the shape the Agent's own seams declare
// (containerOps, containerRemovalAPI, imageAPI, networkOps): plain arguments
// in, the one value the caller wants out.
//
// The SDK wraps every call in an options struct and a result struct, and it is
// still a v0 module whose signatures move between releases. Keeping that
// translation in this file means an SDK change is absorbed here instead of in
// every runtime path and every test fake.
//
// The adapter adds no behaviour: no retries, no error rewriting, no defaults.
// Errors are returned exactly as the SDK produced them, so cerrdefs checks and
// client.IsErrConnectionFailed keep working on them.
type dockerClient struct {
	sdk *client.Client
}

// newDockerClient builds a client from the environment (DOCKER_HOST and
// friends). The SDK negotiates the API version with the daemon on the first
// request, down to its minimum of 1.40 (Docker 19.03).
func newDockerClient(opts ...client.Opt) (*dockerClient, error) {
	sdk, err := client.New(opts...)
	if err != nil {
		return nil, err
	}
	return &dockerClient{sdk: sdk}, nil
}

func (c *dockerClient) Close() error { return c.sdk.Close() }

// Ping reports whether the daemon answers.
func (c *dockerClient) Ping(ctx context.Context) (client.PingResult, error) {
	return c.sdk.Ping(ctx, client.PingOptions{})
}

func (c *dockerClient) Info(ctx context.Context) (system.Info, error) {
	res, err := c.sdk.Info(ctx, client.InfoOptions{})
	return res.Info, err
}

func (c *dockerClient) ContainerList(ctx context.Context, options client.ContainerListOptions) ([]container.Summary, error) {
	res, err := c.sdk.ContainerList(ctx, options)
	return res.Items, err
}

func (c *dockerClient) ContainerInspect(ctx context.Context, containerID string) (container.InspectResponse, error) {
	res, err := c.sdk.ContainerInspect(ctx, containerID, client.ContainerInspectOptions{})
	return res.Container, err
}

func (c *dockerClient) ContainerCreate(ctx context.Context, config *container.Config, hostConfig *container.HostConfig, networkingConfig *network.NetworkingConfig, platform *ocispec.Platform, containerName string) (container.CreateResponse, error) {
	res, err := c.sdk.ContainerCreate(ctx, client.ContainerCreateOptions{
		Config:           config,
		HostConfig:       hostConfig,
		NetworkingConfig: networkingConfig,
		Platform:         platform,
		Name:             containerName,
	})
	return container.CreateResponse{ID: res.ID, Warnings: res.Warnings}, err
}

func (c *dockerClient) ContainerStart(ctx context.Context, containerID string, options client.ContainerStartOptions) error {
	_, err := c.sdk.ContainerStart(ctx, containerID, options)
	return err
}

func (c *dockerClient) ContainerStop(ctx context.Context, containerID string, options client.ContainerStopOptions) error {
	_, err := c.sdk.ContainerStop(ctx, containerID, options)
	return err
}

func (c *dockerClient) ContainerKill(ctx context.Context, containerID, signal string) error {
	_, err := c.sdk.ContainerKill(ctx, containerID, client.ContainerKillOptions{Signal: signal})
	return err
}

func (c *dockerClient) ContainerRemove(ctx context.Context, containerID string, options client.ContainerRemoveOptions) error {
	_, err := c.sdk.ContainerRemove(ctx, containerID, options)
	return err
}

func (c *dockerClient) ContainerWait(ctx context.Context, containerID string, condition container.WaitCondition) (<-chan container.WaitResponse, <-chan error) {
	res := c.sdk.ContainerWait(ctx, containerID, client.ContainerWaitOptions{Condition: condition})
	return res.Result, res.Error
}

func (c *dockerClient) ContainerLogs(ctx context.Context, containerID string, options client.ContainerLogsOptions) (io.ReadCloser, error) {
	return c.sdk.ContainerLogs(ctx, containerID, options)
}

// ContainerAttach returns the hijacked connection; the caller closes it.
func (c *dockerClient) ContainerAttach(ctx context.Context, containerID string, options client.ContainerAttachOptions) (client.HijackedResponse, error) {
	res, err := c.sdk.ContainerAttach(ctx, containerID, options)
	return res.HijackedResponse, err
}

// ContainerStats returns the raw stats stream (one JSON document per sample
// when stream is true); the caller closes it.
func (c *dockerClient) ContainerStats(ctx context.Context, containerID string, stream bool) (io.ReadCloser, error) {
	res, err := c.sdk.ContainerStats(ctx, containerID, client.ContainerStatsOptions{Stream: stream})
	return res.Body, err
}

// ContainerExecCreate returns the id of the new exec instance.
func (c *dockerClient) ContainerExecCreate(ctx context.Context, containerID string, options client.ExecCreateOptions) (string, error) {
	res, err := c.sdk.ExecCreate(ctx, containerID, options)
	return res.ID, err
}

// ContainerExecAttach starts the exec and returns its hijacked connection; the
// caller closes it.
func (c *dockerClient) ContainerExecAttach(ctx context.Context, execID string, options client.ExecAttachOptions) (client.HijackedResponse, error) {
	res, err := c.sdk.ExecAttach(ctx, execID, options)
	return res.HijackedResponse, err
}

func (c *dockerClient) ImageInspect(ctx context.Context, ref string, opts ...client.ImageInspectOption) (image.InspectResponse, error) {
	res, err := c.sdk.ImageInspect(ctx, ref, opts...)
	return res.InspectResponse, err
}

func (c *dockerClient) ImagePull(ctx context.Context, ref string, options client.ImagePullOptions) (io.ReadCloser, error) {
	return c.sdk.ImagePull(ctx, ref, options)
}

func (c *dockerClient) ImagesPrune(ctx context.Context, pruneFilter client.Filters) (image.PruneReport, error) {
	res, err := c.sdk.ImagePrune(ctx, client.ImagePruneOptions{Filters: pruneFilter})
	return res.Report, err
}

func (c *dockerClient) NetworkList(ctx context.Context, options client.NetworkListOptions) ([]network.Summary, error) {
	res, err := c.sdk.NetworkList(ctx, options)
	return res.Items, err
}

func (c *dockerClient) NetworkCreate(ctx context.Context, name string, options client.NetworkCreateOptions) (network.CreateResponse, error) {
	res, err := c.sdk.NetworkCreate(ctx, name, options)
	return network.CreateResponse{ID: res.ID}, err
}
