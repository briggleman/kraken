//go:build dockerlive

package agent

// The live smoke test (#489): the one test in this package that talks to a
// real Docker daemon. Everything else runs against fakes, which prove the
// Agent's logic and nothing about the wire: how the SDK frames an attach
// stream, what the daemon makes of a typed host IP, whether a wait survives.
//
// It drives a throwaway server through the DockerRuntime the Agent ships:
// create, install, start, console replay and follow, a console command, stats,
// exec, stop, a start that recreates the container, a crash the watchdog must
// notice, remove, and the dangling-image prune. It follows whichever container
// mode the daemon is in, so run it once against a Linux daemon and once
// against a Windows one.
//
//	make smoke-docker
//	go test -tags dockerlive -run TestLiveDockerSmoke -count=1 -v ./internal/agent/
//
// KRAKEN_SMOKE_IMAGE overrides the image (default: alpine on Linux, nanoserver
// on Windows; any image with a shell works). The test only touches containers
// named kraken_smoke-*, and it prunes dangling images, as the Agent does every
// week.

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	cerrdefs "github.com/containerd/errdefs"
	"github.com/moby/moby/client"

	"github.com/briggleman/kraken/internal/shared/agentpb"
)

const (
	smokeLinuxImage   = "alpine:3"
	smokeWindowsImage = "mcr.microsoft.com/windows/nanoserver:ltsc2022"

	// The server prints smokeReady, then echoes every console line back with
	// a "got:" prefix, and exits 3 when the line is "crash". The Linux one
	// exits on SIGTERM, as a shell running as PID 1 otherwise ignores it and
	// every stop would wait out the full grace period.
	smokeReady     = "smoke-ready"
	smokeLinuxCmd  = `trap 'exit 0' TERM; echo smoke-ready; while read line; do echo "got:$line"; if [ "$line" = crash ]; then exit 3; fi; done`
	smokeWinCmd    = `echo smoke-ready& cmd /V:ON /C for /L %n in (1,0,2) do @(set line=^& set /p line=^& echo got:!line!^& if [!line!]==[crash] exit 3)`
	smokeInstall   = `echo smoke-install-out&& echo smoke-install-err 1>&2&& echo installed> install-marker.txt`
	smokeCrashCode = 3
)

func TestLiveDockerSmoke(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
	defer cancel()

	scratch := t.TempDir()
	t.Setenv("KRAKEN_DATA_DIR", filepath.Join(scratch, "data"))
	t.Setenv("KRAKEN_STATE_DIR", filepath.Join(scratch, "state"))
	t.Setenv("KRAKEN_BACKUP_DIR", filepath.Join(scratch, "backups"))
	for _, dir := range []string{"data", "state", "backups"} {
		if err := os.MkdirAll(filepath.Join(scratch, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	d, err := NewDockerRuntime(ctx, "live-smoke", "linux", false, "live-smoke")
	if err != nil {
		t.Fatalf("new runtime: %v", err)
	}
	defer d.Close()
	if ok, why := d.RuntimeHealth(); !ok {
		t.Fatalf("no Docker daemon to test against: %s", why)
	}
	windows := d.isWindows()

	image := os.Getenv("KRAKEN_SMOKE_IMAGE")
	startup, execCmd := smokeLinuxCmd, []string{"/bin/sh", "-c", "echo exec-ok"}
	if windows {
		startup, execCmd = smokeWinCmd, []string{"cmd", "/C", "echo exec-ok"}
	}
	if image == "" {
		image = smokeLinuxImage
		if windows {
			image = smokeWindowsImage
		}
	}

	id := "smoke-" + smokeSuffix(t)
	name := containerName(id)
	hostPort := freeTCPPort(t)
	spec := &agentpb.ServerSpec{
		ServerId:       id,
		Image:          image,
		StartupCommand: startup,
		Env:            map[string]string{"KRAKEN_SMOKE": "1"},
		MemoryLimitMb:  512,
		ReadyRegex:     smokeReady,
		Ports:          []*agentpb.PortMapping{{Name: "game", Protocol: "tcp", ContainerPort: 27015, HostPort: hostPort}},
	}
	// Whatever happens below, leave nothing on the daemon or the disk.
	t.Cleanup(func() {
		cctx, ccancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer ccancel()
		if err := d.Remove(cctx, id, true); err != nil {
			t.Logf("cleanup: %v", err)
		}
		d.installCleanup.Wait()
	})

	step := func(name string, fn func(t *testing.T)) {
		t.Helper()
		began := time.Now()
		if !t.Run(name, fn) {
			t.Fatalf("%s failed; stopping here", name)
		}
		t.Logf("%s ok (%s)", name, time.Since(began).Round(time.Millisecond))
	}

	step("daemon", func(t *testing.T) {
		ping, err := d.cli.Ping(ctx)
		if err != nil {
			t.Fatalf("ping: %v", err)
		}
		info, err := d.cli.Info(ctx)
		if err != nil {
			t.Fatalf("info: %v", err)
		}
		t.Logf("daemon %s on %s (%s), API %s, client negotiated %s, isolation %q",
			info.ServerVersion, info.OSType, info.OperatingSystem, ping.APIVersion, d.cli.sdk.ClientVersion(), info.Isolation)
		ni, err := d.NodeInfo(ctx)
		if err != nil {
			t.Fatalf("node info: %v", err)
		}
		if ni.GetRuntimeStatus() != agentpb.RuntimeStatus_RUNTIME_STATUS_OK {
			t.Fatalf("node info runtime status = %v, want OK", ni.GetRuntimeStatus())
		}
		nets, err := d.cli.NetworkList(ctx, client.NetworkListOptions{})
		if err != nil {
			t.Fatalf("network list: %v", err)
		}
		if len(nets) == 0 {
			t.Fatal("network list: the daemon reported no networks")
		}
	})

	step("create", func(t *testing.T) {
		if err := d.Create(ctx, spec); err != nil {
			t.Fatalf("create: %v", err)
		}
	})

	step("install", func(t *testing.T) {
		var lines []string
		var completed bool
		var failed string
		err := d.Install(ctx, &agentpb.InstallServerRequest{
			ServerId: id, Image: image, InstallScript: smokeInstall, MemoryLimitMb: 512,
		}, func(ev *agentpb.InstallEvent) error {
			switch {
			case ev.GetLogLine() != "":
				lines = append(lines, ev.GetLogLine())
			case ev.GetCompleted():
				completed = true
			case ev.GetFailed() != "":
				failed = ev.GetFailed()
			}
			return nil
		})
		all := strings.Join(lines, "\n")
		if err != nil || failed != "" || !completed {
			t.Fatalf("install: err=%v failed=%q completed=%v\n%s", err, failed, completed, all)
		}
		// Both halves of the multiplexed log stream must come through.
		for _, want := range []string{"smoke-install-out", "smoke-install-err"} {
			if !strings.Contains(all, want) {
				t.Errorf("install output lacks %q:\n%s", want, all)
			}
		}
		marker := filepath.Join(d.localDir(id), "install-marker.txt")
		if b, err := os.ReadFile(marker); err != nil || !strings.Contains(string(b), "installed") {
			t.Errorf("the install container's write did not reach the host data dir: %q, %v", b, err)
		}
		// The exited install container is removed in the background.
		d.installCleanup.Wait()
		if _, err := d.cli.ContainerInspect(ctx, installContainerName(id)); !cerrdefs.IsNotFound(err) {
			t.Errorf("install container still present after cleanup: err=%v", err)
		}
	})

	start := func(t *testing.T) {
		t.Helper()
		st, err := d.Power(ctx, id, agentpb.PowerAction_POWER_ACTION_START)
		if err != nil {
			t.Fatalf("start: %v", err)
		}
		if st != agentpb.ServerState_SERVER_STATE_STARTING {
			t.Fatalf("start returned %v, want STARTING", st)
		}
		// RUNNING only once the watchdog has read the ready line off the log.
		waitState(ctx, t, d, id, agentpb.ServerState_SERVER_STATE_RUNNING, 3*time.Minute)
	}

	step("start", func(t *testing.T) {
		start(t)
		insp, err := d.cli.ContainerInspect(ctx, name)
		if err != nil {
			t.Fatalf("inspect: %v", err)
		}
		if insp.State == nil || !insp.State.Running {
			t.Fatalf("container is not running: %+v", insp.State)
		}
		if got := insp.HostConfig.Memory; got != 512*1024*1024 {
			t.Errorf("memory limit = %d, want 512 MiB", got)
		}
		// The published port, as the daemon recorded it: the host IP travels
		// as a typed address now, and a daemon that misreads it publishes
		// nothing.
		var bound []string
		for port, bindings := range insp.HostConfig.PortBindings {
			for _, b := range bindings {
				bound = append(bound, port.String()+"->"+b.HostIP.String()+":"+b.HostPort)
			}
		}
		want := "27015/tcp->0.0.0.0:" + strconv.Itoa(int(hostPort))
		if len(bound) != 1 || bound[0] != want {
			t.Errorf("port bindings = %v, want [%s]", bound, want)
		}
		if !windows {
			// Linux publishes through a host listener we can reach; nothing
			// listens inside, so a refused or reset dial is fine. What must
			// not happen is the port being absent from the live settings.
			if insp.NetworkSettings == nil || len(insp.NetworkSettings.Ports) == 0 {
				t.Errorf("no live port mappings in network settings")
			}
		}
	})

	step("console", func(t *testing.T) {
		cctx, ccancel := context.WithCancel(ctx)
		defer ccancel()
		console := followConsole(cctx, d, id)
		console.waitFor(t, smokeReady, time.Minute) // replayed from the tail
		if err := d.SendCommand(ctx, id, "hello-smoke"); err != nil {
			t.Fatalf("send command: %v", err)
		}
		console.waitFor(t, "got:hello-smoke", time.Minute) // followed live
		// A second attach: the first one's close must not have shut stdin.
		if err := d.SendCommand(ctx, id, "again-smoke"); err != nil {
			t.Fatalf("second send command: %v", err)
		}
		console.waitFor(t, "got:again-smoke", time.Minute)
	})

	step("stats", func(t *testing.T) {
		sctx, scancel := context.WithTimeout(ctx, 2*time.Minute)
		defer scancel()
		var samples []*agentpb.ResourceStats
		err := d.StreamStats(sctx, id, 1000, func(s *agentpb.ResourceStats) error {
			samples = append(samples, s)
			if len(samples) == 3 {
				scancel()
			}
			return nil
		})
		if len(samples) < 3 {
			t.Fatalf("got %d stats samples, want 3 (err=%v)", len(samples), err)
		}
		last := samples[len(samples)-1]
		t.Logf("stats: cpu=%.2f%% mem=%dMiB/%dMiB rx=%d tx=%d uptime=%ds disk=%dMiB",
			last.CpuPercent, last.MemoryUsedMb, last.MemoryLimitMb, last.NetRxBytes, last.NetTxBytes, last.UptimeSeconds, last.DiskUsedMb)
		if last.MemoryLimitMb != 512 {
			t.Errorf("stats memory limit = %d MiB, want 512", last.MemoryLimitMb)
		}
		if last.UptimeSeconds <= 0 {
			t.Errorf("stats uptime = %d, want > 0 (the start time did not parse)", last.UptimeSeconds)
		}
		if last.CpuPercent < 0 || last.CpuPercent > 6400 {
			t.Errorf("stats cpu = %.2f%%, not a plausible reading", last.CpuPercent)
		}
		if windows && last.MemoryUsedMb <= 0 {
			t.Errorf("stats memory used = %d MiB, want > 0", last.MemoryUsedMb)
		}
	})

	step("exec", func(t *testing.T) {
		out, err := d.execCapture(ctx, id, execCmd)
		if err != nil {
			t.Fatalf("exec: %v", err)
		}
		if !strings.Contains(string(out), "exec-ok") {
			t.Fatalf("exec output = %q, want it to contain exec-ok", out)
		}
	})

	step("stop", func(t *testing.T) {
		st, err := d.Power(ctx, id, agentpb.PowerAction_POWER_ACTION_STOP)
		if err != nil {
			t.Fatalf("stop: %v", err)
		}
		if st != agentpb.ServerState_SERVER_STATE_OFFLINE {
			t.Fatalf("stop returned %v, want OFFLINE", st)
		}
		insp, err := d.cli.ContainerInspect(ctx, name)
		if err != nil {
			t.Fatalf("inspect after stop: %v", err)
		}
		if insp.State == nil || insp.State.Running {
			t.Fatalf("container still running after stop: %+v", insp.State)
		}
		// An operator stop is not a crash, however the process exited.
		waitState(ctx, t, d, id, agentpb.ServerState_SERVER_STATE_OFFLINE, 30*time.Second)
	})

	step("restart-and-crash", func(t *testing.T) {
		before, err := d.cli.ContainerInspect(ctx, name)
		if err != nil {
			t.Fatalf("inspect: %v", err)
		}
		start(t) // a stopped container is removed and recreated
		after, err := d.cli.ContainerInspect(ctx, name)
		if err != nil {
			t.Fatalf("inspect: %v", err)
		}
		if after.ID == before.ID {
			t.Errorf("start reused the stopped container %s; it should recreate it", before.ID)
		}
		// The process exits on its own: only the watchdog's wait can see it.
		if err := d.SendCommand(ctx, id, "crash"); err != nil {
			t.Fatalf("send crash: %v", err)
		}
		waitState(ctx, t, d, id, agentpb.ServerState_SERVER_STATE_CRASHED, 2*time.Minute)
		st, err := d.Status(ctx, id)
		if err != nil {
			t.Fatalf("status: %v", err)
		}
		if !st.ExitCodeKnown || st.LastExitCode != smokeCrashCode {
			t.Errorf("crash exit code = %d (known=%v), want %d", st.LastExitCode, st.ExitCodeKnown, smokeCrashCode)
		}
	})

	step("remove", func(t *testing.T) {
		if err := d.Remove(ctx, id, true); err != nil {
			t.Fatalf("remove: %v", err)
		}
		if _, err := d.cli.ContainerInspect(ctx, name); !cerrdefs.IsNotFound(err) {
			t.Errorf("container still present after remove: err=%v", err)
		}
		if _, err := os.Stat(d.localDir(id)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("data dir still present after remove: err=%v", err)
		}
		st, err := d.Status(ctx, id)
		if err != nil || st.State != agentpb.ServerState_SERVER_STATE_OFFLINE {
			t.Errorf("status after remove = %v, %v; want OFFLINE", st.GetState(), err)
		}
	})

	step("image-prune", func(t *testing.T) {
		report, err := d.images.ImagesPrune(ctx, make(client.Filters).Add("dangling", "true"))
		if err != nil {
			t.Fatalf("prune dangling images: %v", err)
		}
		t.Logf("pruned %d dangling image layers, %d bytes reclaimed", len(report.ImagesDeleted), report.SpaceReclaimed)
	})
}

// waitState polls Status until the server reads want, or fails the test.
func waitState(ctx context.Context, t *testing.T, d *DockerRuntime, id string, want agentpb.ServerState, within time.Duration) {
	t.Helper()
	deadline := time.Now().Add(within)
	var last agentpb.ServerState
	for {
		st, err := d.Status(ctx, id)
		if err != nil {
			t.Fatalf("status: %v", err)
		}
		if last = st.State; last == want {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("server state is %v after %s, want %v", last, within, want)
		}
		time.Sleep(250 * time.Millisecond)
	}
}

// consoleFollower collects a server's console lines as StreamConsole emits them.
type consoleFollower struct {
	mu    sync.Mutex
	lines []string
	err   error
	done  bool
}

func followConsole(ctx context.Context, d *DockerRuntime, id string) *consoleFollower {
	f := &consoleFollower{}
	go func() {
		err := d.StreamConsole(ctx, id, -1, func(l *agentpb.ConsoleLine) error {
			f.mu.Lock()
			f.lines = append(f.lines, l.Text)
			f.mu.Unlock()
			return nil
		})
		f.mu.Lock()
		f.err, f.done = err, true
		f.mu.Unlock()
	}()
	return f
}

// waitFor fails the test unless a console line containing want shows up.
func (f *consoleFollower) waitFor(t *testing.T, want string, within time.Duration) {
	t.Helper()
	deadline := time.Now().Add(within)
	for {
		f.mu.Lock()
		lines, done, err := append([]string(nil), f.lines...), f.done, f.err
		f.mu.Unlock()
		for _, l := range lines {
			if strings.Contains(l, want) {
				return
			}
		}
		if done || time.Now().After(deadline) {
			t.Fatalf("console never showed %q (stream ended=%v, err=%v); it showed:\n%s", want, done, err, strings.Join(lines, "\n"))
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func smokeSuffix(t *testing.T) string {
	t.Helper()
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(b)
}

// freeTCPPort asks the OS for a port nothing is listening on right now.
func freeTCPPort(t *testing.T) int32 {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return int32(l.Addr().(*net.TCPAddr).Port) // #nosec G115 -- a TCP port
}
