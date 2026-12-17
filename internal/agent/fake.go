package agent

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"google.golang.org/grpc/codes"
	grpcstatus "google.golang.org/grpc/status"

	"github.com/moby/moby/api/types/container"

	"github.com/briggleman/kraken/internal/shared/agentpb"
)

// FakeRuntime is an in-memory Runtime that simulates installs, power actions,
// console output, and stats. It lets the Agent run end-to-end without Docker —
// used for local development and tests. It is concurrency-safe.
type FakeRuntime struct {
	nodeID      string
	os          string
	wineEnabled bool
	version     string
	binarySHA   string

	mu      sync.Mutex
	states  map[string]agentpb.ServerState
	configs map[string]map[string]string     // serverID → path → content
	backups map[string][]*agentpb.BackupInfo // serverID → backups
	files   map[string]map[string]*fakeFile  // serverID → logical path → entry (see tree)
	queries map[string]*agentpb.PlayerQuery  // serverID → the spec's player query (see fakeRoster)
	// runs counts container "runs" per server: every start, restart and stop
	// bumps it, and an open console stream ends when it moves — the way
	// Docker's log follow ends when the container it was following stops. That
	// is what lets the Panel's reconnect-on-restart path be exercised here.
	runs map[string]int
	// containers is which servers have a game container on the "host": one is
	// created by the first start and outlives a stop (Docker keeps an exited
	// container for the next start), and it goes when the server is removed or
	// an install pass clears the stopped one ahead of itself — the three events
	// that decide it on the Docker runtime. NodeInfo reports each with the
	// state Docker would give it.
	containers map[string]bool
	// installScripts records the script of every install pass, per server, in
	// order. The install phase runs more than once per server now (create, then
	// again before every start — #307) and the passes differ, so what a pass
	// actually sent is worth asserting: the pre-start pass must carry the
	// vanilla install script and NOT the BepInEx overlay.
	installScripts map[string][]string
	// holders simulates containers that still have a server's data dir mounted
	// (see HoldDataDir). The install pass runs them through the same guard
	// policy as the Docker runtime: a live one refuses the pass before any
	// install container exists, a stopped one is removed.
	holders map[string][]dataDirHolder
	// installs gates starts while an install pass runs, as on DockerRuntime.
	installs installGate
	// installErr, when set, makes every install fail with this reason — the
	// failure path of an update pass (the server must land install_failed, not
	// start over a half-written tree).
	installErr string
	// installOutcomes scripts the SteamCMD verdict of each install pass, per
	// server, in order (see WithFakeInstallOutcomes).
	installOutcomes []string
	// dataDir, when set, is a real directory holding a subdirectory per
	// server that the orphan recovery scans (see WithFakeDataDir).
	dataDir string
	// powerErrs makes the named power actions fail instead of running (see
	// WithFakePowerFailure). The recorded state is left alone, the way it is on
	// a node the Panel cannot reach: the container goes on doing what it was.
	powerErrs map[agentpb.PowerAction]string
	// powerFailures makes the named power actions fail with exactly this
	// error, the way the Docker runtime's would (see WithFakePowerError).
	powerFailures map[agentpb.PowerAction]error
	// installDelay, when set, is how long each install step lingers, so the
	// installing state is observable from a browser instead of flashing past
	// in microseconds. The install-progress UI is otherwise unreachable on the
	// fake-live stack. Zero (the default) keeps tests fast.
	installDelay time.Duration
	// appBuilds is what the fake's SteamCMD "knows" for the build check (#392):
	// app id (or "app@branch" for a non-public branch) → the current build.
	// An install writes that build into the server's appmanifest, as a real
	// pass would, so a later bump makes the server read as behind. Nil means
	// every app is unknown; appBuildsErr, when set, fails the whole RPC (an
	// Unimplemented status plays an Agent that predates it).
	appBuilds    map[string]FakeAppBuild
	appBuildsErr error
	// removals records every Remove, and removeErr, when set, makes them fail
	// (see SetRemoveFailure).
	removals  []FakeRemoval
	removeErr string
	// removeGate, when set, holds every Remove until it is closed (see
	// HoldRemovals) — a removal that hangs on the node.
	removeGate chan struct{}
	// purges records every PurgeBackups, and sharedBackups makes the fake a
	// node whose archives sit on a shared target, which a purge keeps (see
	// SetSharedBackupTarget).
	purges        []string
	sharedBackups string
	// backupErr, when set, makes every backup land FAILED with this reason
	// (see SetBackupFailure).
	backupErr string
	// backupPending, when non-zero, makes new backups start PENDING and land
	// after that many ListBackups calls (never, when negative); pendingLeft
	// counts down per archive (see SetBackupPending).
	backupPending int
	pendingLeft   map[string]int
	// powerFailN fails the next N power actions of a kind with Unavailable,
	// the way a node that went away does (see FailNextPower).
	powerFailN map[agentpb.PowerAction]int
	// removeHook, when set, runs at the start of every Remove (see
	// SetRemoveHook) — the moment a test checks what was true before it.
	removeHook func(serverID string, deleteData bool)
	// listBackupsHook, when set, runs at the start of every ListBackups (see
	// SetListBackupsHook).
	listBackupsHook func(serverID string)
	// nodeInfoFailN fails the next N NodeInfo calls with Unavailable (see
	// FailNextNodeInfo).
	nodeInfoFailN int
	// fileErr, when set, is what every file operation that reads or changes the
	// tree fails with (see WithFakeFileError).
	fileErr error
	// restoreEvents is the synthetic sequence RestoreBackupStream emits (see
	// WithFakeRestoreProgress); nil means the default one, sized to the
	// archive's recorded size. restoreErr fails every restore, streamed or
	// unary, with that reason after the events. restoreGate, when set, holds a
	// streamed restore open after its events until it is closed, so a test can
	// look at the Panel while the restore is still in flight.
	restoreEvents []*agentpb.RestoreEvent
	restoreErr    string
	restoreGate   <-chan struct{}
	// restores records every restore request, per server, as "stream:<id>" or
	// "unary:<id>" — which path the Panel took is the thing worth asserting.
	restores map[string][]string
	// powerHook, when set, runs inside every power action before it returns —
	// the moment a test needs to write the Panel's row "while" the Agent is
	// restarting the server.
	powerHook func(serverID string, action agentpb.PowerAction)
	// watchdog plays the Docker runtime's crash watchdog restart counter, per
	// server (see SimulateWatchdogRestart): what Status reports as
	// watchdog_restarts and when the latest one began. An operator start or
	// restart arms a fresh watchdog there, so it clears the entry here.
	watchdog map[string]fakeWatchdog
	// rosters is each server's online players for a "log" player query,
	// seeded with two on first read and changed by the join and leave drill
	// triggers (see SendCommand).
	rosters map[string][]*agentpb.OnlinePlayer
	// backupFails makes one server's backups land FAILED with this reason —
	// the backupfail drill trigger; it wins over backupErr for that server.
	backupFails map[string]string
	// runtimeDown makes the node report its container runtime unreachable,
	// so the Panel reads it partial — the "runtime down" drill trigger.
	runtimeDown bool
}

// fakeWatchdog is one server's simulated watchdog restart count.
type fakeWatchdog struct {
	restarts int32
	lastMs   int64
}

// SetPowerHook installs fn to run inside every subsequent power action, before
// the action's result is returned (nil clears it).
func (f *FakeRuntime) SetPowerHook(fn func(serverID string, action agentpb.PowerAction)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.powerHook = fn
}

// FakeOption customizes a FakeRuntime at construction time. It exists so the
// fixture can grow without breaking the call sites that don't care.
type FakeOption func(*FakeRuntime)

// WithFakeBinarySHA makes the fake report a self-reported agent binary hash in
// NodeInfo, the way an agent with a real self-updater does.
//
// The fake has no SelfUpdater, so Service.GetNodeInfo leaves BinarySha256 alone
// (it only fills it in when an updater is wired) — which is what makes reporting
// it from the runtime work, and what keeps a real updater authoritative if both
// are ever present. Without this, the Panel's artifact-identity branches (#93,
// #178, #186) are unreachable through the HTTP handler in a test.
func WithFakeBinarySHA(sha string) FakeOption {
	return func(f *FakeRuntime) { f.binarySHA = sha }
}

// WithFakeInstallFailure makes every install pass fail with the given reason,
// the way a SteamCMD pass that cannot reach the depot does. It is how the
// Panel's install-failure paths — including a failed pre-start update pass —
// are reachable without a container runtime.
func WithFakeInstallFailure(reason string) FakeOption {
	return func(f *FakeRuntime) { f.installErr = reason }
}

// WithFakeInstallOutcomes scripts what SteamCMD prints at the end of each
// install pass, per server: pass n (counting every pass the fake has run for
// that server, the automatic retry included) ends with lines[n] in place of the
// success line. An empty entry, or a pass beyond the list, succeeds. Unlike
// WithFakeInstallFailure this goes through the real verdict and recovery path,
// so "Error! App '1' state is 0x602 after update job." with an orphaned
// `…~RF<hex>.TMP` in the tree is cleared and retried exactly as on a node.
func WithFakeInstallOutcomes(lines ...string) FakeOption {
	return func(f *FakeRuntime) { f.installOutcomes = append([]string(nil), lines...) }
}

// WithFakeDataDir gives the fake a real directory — a test's t.TempDir() — to
// run the orphan recovery's scanner over: server id's data is dir/<id> (see
// DataDir). The in-memory Files tree is separate and unaffected.
func WithFakeDataDir(dir string) FakeOption {
	return func(f *FakeRuntime) { f.dataDir = dir }
}

// WithFakePowerFailure makes the given power action fail with
// codes.Unavailable, the way one does when the Panel's channel to the node has
// gone (a tunnel session that dropped, an Agent that is not answering). The
// server's recorded state is untouched — that is the point: the game keeps
// running while the Panel's call fails, which is the divergence the Panel's
// update pass has to handle without lying about the install tree (#328).
func WithFakePowerFailure(action agentpb.PowerAction, reason string) FakeOption {
	return func(f *FakeRuntime) {
		if f.powerErrs == nil {
			f.powerErrs = make(map[agentpb.PowerAction]string)
		}
		f.powerErrs[action] = reason
	}
}

// WithFakePowerError makes the given power action fail with err as the runtime
// returned it — a Docker engine that is down, a socket the Agent may not open —
// so the Panel's answer to a non-file failure is testable through the real
// gRPC path, classification included.
func WithFakePowerError(action agentpb.PowerAction, err error) FakeOption {
	return func(f *FakeRuntime) {
		if f.powerFailures == nil {
			f.powerFailures = make(map[agentpb.PowerAction]error)
		}
		f.powerFailures[action] = err
	}
}

// WithFakeInstallDelay makes every install step linger for d before the next
// one is emitted (see installDelay). cmd/agent wires KRAKEN_FAKE_INSTALL_DELAY
// to it for the fake-live stack.
func WithFakeInstallDelay(d time.Duration) FakeOption {
	return func(f *FakeRuntime) { f.installDelay = d }
}

// FakeAppBuild is one app's current build as the fake's SteamCMD reports it.
type FakeAppBuild struct {
	BuildID     string
	TimeUpdated int64 // Unix seconds; 0 leaves it unset
}

// WithFakeAppBuilds seeds the builds the fake's SteamCMD reports (see
// appBuilds). Keys are app ids, or "app@branch" for a non-public branch.
func WithFakeAppBuilds(builds map[string]FakeAppBuild) FakeOption {
	return func(f *FakeRuntime) {
		f.appBuilds = make(map[string]FakeAppBuild, len(builds))
		for k, v := range builds {
			f.appBuilds[k] = v
		}
	}
}

// SetAppBuild changes what the fake's SteamCMD reports for one app from now
// on — "Steam shipped a new build". Servers installed before the change keep
// the old build in their manifest.
func (f *FakeRuntime) SetAppBuild(key string, b FakeAppBuild) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.appBuilds == nil {
		f.appBuilds = make(map[string]FakeAppBuild)
	}
	f.appBuilds[key] = b
}

// SetAppBuildsError makes every AppBuilds call fail with err until cleared
// with nil. A gRPC Unimplemented status plays an Agent that predates the RPC.
func (f *FakeRuntime) SetAppBuildsError(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.appBuildsErr = err
}

// AppBuilds answers the build check from the seeded table: one entry per
// requested app, in request order, with a per-app error for an app or branch
// the table does not know.
func (f *FakeRuntime) AppBuilds(_ context.Context, req *agentpb.GetAppBuildsRequest) (*agentpb.GetAppBuildsResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.appBuildsErr != nil {
		return nil, f.appBuildsErr
	}
	resp := &agentpb.GetAppBuildsResponse{}
	for _, q := range req.GetApps() {
		out := &agentpb.AppBuild{AppId: q.GetAppId(), Branch: q.GetBranch()}
		b, ok := f.appBuildLocked(q.GetAppId(), q.GetBranch())
		if !ok {
			out.Error = "no build for app " + q.GetAppId() + " on branch " + q.GetBranch()
		} else {
			out.BuildId, out.TimeUpdated = b.BuildID, b.TimeUpdated
		}
		resp.Builds = append(resp.Builds, out)
	}
	return resp, nil
}

// appBuildLocked looks an app and branch up in the seeded table. Callers hold f.mu.
func (f *FakeRuntime) appBuildLocked(appID, branch string) (FakeAppBuild, bool) {
	if branch != "" && branch != "public" {
		b, ok := f.appBuilds[appID+"@"+branch]
		return b, ok
	}
	b, ok := f.appBuilds[appID]
	return b, ok
}

// writeAppManifestLocked records a finished install's build in the server's
// steamapps/appmanifest_<app>.acf, the way SteamCMD does, when the install env
// names an APP_ID the table knows. Callers hold f.mu.
func (f *FakeRuntime) writeAppManifestLocked(serverID string, env map[string]string) {
	appID := env["APP_ID"]
	if appID == "" {
		return
	}
	b, ok := f.appBuildLocked(appID, "public")
	if !ok {
		return
	}
	updated := b.TimeUpdated
	if updated == 0 {
		updated = time.Now().Unix()
	}
	acf := "\"AppState\"\n{\n" +
		"\t\"appid\"\t\t\"" + appID + "\"\n" +
		"\t\"Universe\"\t\t\"1\"\n" +
		"\t\"name\"\t\t\"fake app " + appID + "\"\n" +
		"\t\"StateFlags\"\t\t\"4\"\n" +
		"\t\"installdir\"\t\t\"fake\"\n" +
		"\t\"LastUpdated\"\t\t\"" + strconv.FormatInt(updated, 10) + "\"\n" +
		"\t\"buildid\"\t\t\"" + b.BuildID + "\"\n" +
		"}\n"
	f.putFile(f.tree(serverID), fakePath("steamapps/appmanifest_"+appID+".acf"), []byte(acf))
}

// WithFakeFileError makes every file operation that reads or changes the tree
// (read, stat, download, mkdir, write, move, copy, delete) fail with err, the
// way a real node's filesystem refuses one: a save file a running game holds
// open, a directory the Agent may not write. It is how the Panel's mapping of
// those failures to HTTP statuses is exercised through the real gRPC path —
// the error crosses the same interceptor a real Agent's does.
func WithFakeFileError(err error) FakeOption {
	return func(f *FakeRuntime) { f.fileErr = err }
}

// WithFakeRestoreProgress makes RestoreBackupStream emit exactly these events
// (then succeed, unless WithFakeRestoreFailure is also set), so the Panel's
// restore job sees a deterministic meter.
func WithFakeRestoreProgress(events ...*agentpb.RestoreEvent) FakeOption {
	return func(f *FakeRuntime) { f.restoreEvents = events }
}

// WithFakeRestoreFailure makes every restore fail with reason after its events
// — the shape of a real restore that dies mid-swap and rolls back.
func WithFakeRestoreFailure(reason string) FakeOption {
	return func(f *FakeRuntime) { f.restoreErr = reason }
}

// WithFakeRestoreGate holds every restore open — a streamed one after its
// events — until gate is closed (or the call's context ends), so a test can
// observe the server while it is restoring.
func WithFakeRestoreGate(gate <-chan struct{}) FakeOption {
	return func(f *FakeRuntime) { f.restoreGate = gate }
}

// NewFakeRuntime returns a fake runtime identifying as the given node.
func NewFakeRuntime(nodeID, os string, wineEnabled bool, version string, opts ...FakeOption) *FakeRuntime {
	f := &FakeRuntime{
		nodeID: nodeID, os: os, wineEnabled: wineEnabled, version: version,
		states: make(map[string]agentpb.ServerState),
	}
	for _, o := range opts {
		o(f)
	}
	return f
}

var _ Runtime = (*FakeRuntime)(nil)

func (f *FakeRuntime) setState(serverID string, st agentpb.ServerState) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.states[serverID] = st
}

func (f *FakeRuntime) getState(serverID string) agentpb.ServerState {
	f.mu.Lock()
	defer f.mu.Unlock()
	if st, ok := f.states[serverID]; ok {
		return st
	}
	return agentpb.ServerState_SERVER_STATE_OFFLINE
}

// FailNextNodeInfo makes the next n NodeInfo calls fail with Unavailable, then
// lets them through — a node that did not answer one probe and answers the
// next.
func (f *FakeRuntime) FailNextNodeInfo(n int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.nodeInfoFailN = n
}

func (f *FakeRuntime) NodeInfo(_ context.Context) (*agentpb.NodeInfo, error) {
	f.mu.Lock()
	if f.nodeInfoFailN > 0 {
		f.nodeInfoFailN--
		f.mu.Unlock()
		return nil, grpcstatus.Error(codes.Unavailable, "the node did not answer")
	}
	// Every container named with its state, and the running ones counted, exactly
	// as the Docker runtime reports them — the two are built from one walk here
	// for the same reason they come from one container list there: a count that
	// disagrees with its own list would show up as drift the Panel invented. A
	// server that has never started has no container, as on a real host.
	// Like the Docker runtime, the fake never reports an install container: its
	// install pass has none to report.
	var managed []*agentpb.ManagedContainer
	var running int32
	for id := range f.containers {
		state := "exited"
		if f.states[id] == agentpb.ServerState_SERVER_STATE_RUNNING {
			state = "running"
		}
		if agentpb.ContainerStateLive(state) {
			running++
		}
		managed = append(managed, &agentpb.ManagedContainer{ServerId: id, ContainerName: "kraken_" + id, State: state})
	}
	down := f.runtimeDown
	f.mu.Unlock()
	// Map order is random; sort so a test reading the list twice reads it the same
	// way, and so the Panel's set comparison isn't handed gratuitous churn.
	sort.Slice(managed, func(i, j int) bool { return managed[i].ServerId < managed[j].ServerId })
	runtimeStatus, runtimeErr := agentpb.RuntimeStatus_RUNTIME_STATUS_OK, ""
	if down {
		runtimeStatus = agentpb.RuntimeStatus_RUNTIME_STATUS_UNAVAILABLE
		runtimeErr = "the fake container runtime is down (the \"runtime down\" drill trigger)"
	}
	return &agentpb.NodeInfo{
		NodeId:             f.nodeID,
		Os:                 f.os,
		WineEnabled:        f.wineEnabled,
		AgentVersion:       f.version,
		BinarySha256:       f.binarySHA, // empty unless WithFakeBinarySHA was used
		TotalMemoryMb:      16384,
		RunningServers:     running,
		ManagedContainers:  managed,
		ContainersReported: true,
		Host:               PrimaryIP(),
		HostAddresses:      CandidateIPs(),
		ExternalIp:         "203.0.113.10", // documentation IP; lets tests exercise external-IP adoption
		RuntimeStatus:      runtimeStatus,
		RuntimeError:       runtimeErr,
	}, nil
}

func (f *FakeRuntime) Create(_ context.Context, spec *agentpb.ServerSpec) error {
	f.setState(spec.ServerId, agentpb.ServerState_SERVER_STATE_OFFLINE)
	f.mu.Lock()
	if f.queries == nil {
		f.queries = make(map[string]*agentpb.PlayerQuery)
	}
	f.queries[spec.ServerId] = spec.GetPlayerQuery()
	f.mu.Unlock()
	return nil
}

// fakeRoster is what a "log" player query reads on the fake: the server's
// roster, seeded on first read with two players who have been aboard a little
// while, so the drill-in's roster pane (names + time aboard) can be exercised
// without a game. The join and leave drill triggers change it (see
// SendCommand), and Status reports it the way the Docker runtime does, so the
// Panel's player-joined alert can be produced by hand.
func (f *FakeRuntime) fakeRoster(serverID string, now time.Time) (players, cap int32, known bool, names []*agentpb.OnlinePlayer) {
	f.mu.Lock()
	defer f.mu.Unlock()
	q := f.queries[serverID]
	if q.GetMethod() != "log" {
		return 0, 0, false, nil
	}
	roster := f.rosterLocked(serverID, now)
	out := make([]*agentpb.OnlinePlayer, 0, len(roster))
	for _, p := range roster {
		out = append(out, &agentpb.OnlinePlayer{Name: p.GetName(), JoinedUnixMs: p.GetJoinedUnixMs()})
	}
	return int32(len(out)), q.GetMaxPlayers(), true, out // #nosec G115 -- a hand-typed drill roster
}

// rosterLocked returns the server's roster, seeding it on first use. Called
// with f.mu held.
func (f *FakeRuntime) rosterLocked(serverID string, now time.Time) []*agentpb.OnlinePlayer {
	if f.rosters == nil {
		f.rosters = make(map[string][]*agentpb.OnlinePlayer)
	}
	roster, ok := f.rosters[serverID]
	if !ok {
		roster = []*agentpb.OnlinePlayer{
			{Name: "Kestrel", JoinedUnixMs: now.Add(-3 * time.Minute).UnixMilli()},
			{Name: "MossVeil", JoinedUnixMs: now.Add(-40 * time.Second).UnixMilli()},
		}
		f.rosters[serverID] = roster
	}
	return roster
}

// rosterJoin and rosterLeave are the join and leave drill triggers.
func (f *FakeRuntime) rosterJoin(serverID, name string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	roster := f.rosterLocked(serverID, time.Now())
	for _, p := range roster {
		if p.GetName() == name {
			return
		}
	}
	f.rosters[serverID] = append(roster, &agentpb.OnlinePlayer{Name: name, JoinedUnixMs: nowMs()})
}

func (f *FakeRuntime) rosterLeave(serverID, name string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	roster := f.rosterLocked(serverID, time.Now())
	kept := roster[:0]
	for _, p := range roster {
		if p.GetName() != name {
			kept = append(kept, p)
		}
	}
	f.rosters[serverID] = kept
}

// FakeRemoval is one RemoveServer the fake received, with the intent it carried.
type FakeRemoval struct {
	ServerID   string
	DeleteData bool
}

// SetRemoveFailure makes every later Remove fail with the given reason as a
// plain error, the way the Docker runtime reports a removal the daemon refused
// (it reaches the Panel as codes.Unknown, not Unavailable — the node answered);
// "" makes removals succeed again. A runtime switch rather than a FakeOption,
// because what it exists to test is a removal that fails and then, once the
// node recovers, is finished by the Panel's retry (#354).
func (f *FakeRuntime) SetRemoveFailure(reason string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.removeErr = reason
}

// HoldRemovals makes every later Remove hang — recorded, but not answered —
// until the returned func is called, the way a removal stuck on a slow Docker
// daemon does. It is what shows the Panel's health pass does not wait on one.
func (f *FakeRuntime) HoldRemovals() (release func()) {
	gate := make(chan struct{})
	f.mu.Lock()
	f.removeGate = gate
	f.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			f.mu.Lock()
			f.removeGate = nil
			f.mu.Unlock()
			close(gate)
		})
	}
}

// Removals returns every removal that reached the fake — failed ones included —
// in order.
func (f *FakeRuntime) Removals() []FakeRemoval {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]FakeRemoval(nil), f.removals...)
}

// Remove forgets the server, and its files only when deleteData is set — the
// same promise the Docker runtime makes, so a Panel test can tell a removal
// that kept the world from one that did not.
func (f *FakeRuntime) Remove(ctx context.Context, serverID string, deleteData bool) error {
	f.mu.Lock()
	f.removals = append(f.removals, FakeRemoval{ServerID: serverID, DeleteData: deleteData})
	gate, hook := f.removeGate, f.removeHook
	f.mu.Unlock()
	if hook != nil {
		hook(serverID, deleteData)
	}
	if gate != nil {
		select {
		case <-gate:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.removeErr != "" {
		return errors.New(f.removeErr)
	}
	delete(f.states, serverID)
	delete(f.containers, serverID)
	delete(f.watchdog, serverID) // the removal stops the watchdog with the container
	if deleteData {
		delete(f.files, serverID)
	}
	return nil
}

// SetSharedBackupTarget makes later purges keep the archives and report kept as
// the location they were kept on, the way a node whose backups go to a share
// or a configured directory does; "" makes the fake a zero-config node again.
func (f *FakeRuntime) SetSharedBackupTarget(kept string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sharedBackups = kept
}

// Purges returns the server ids every PurgeBackups was asked for, in order.
func (f *FakeRuntime) Purges() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.purges...)
}

// PurgeBackups deletes the server's archives, or keeps them on a shared target.
func (f *FakeRuntime) PurgeBackups(_ context.Context, serverID string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.purges = append(f.purges, serverID)
	if f.sharedBackups != "" {
		return f.sharedBackups, nil
	}
	delete(f.backups, serverID)
	return "", nil
}

// SetBackupFailure makes every later backup land FAILED with reason, the way
// an archive the node could not write does; "" makes them succeed again.
func (f *FakeRuntime) SetBackupFailure(reason string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.backupErr = reason
}

// backupFailure is the reason a backup of serverID fails with, or "": the
// server's own backupfail drill trigger, else the fake-wide SetBackupFailure.
// Called with f.mu held.
func (f *FakeRuntime) backupFailure(serverID string) string {
	if reason := f.backupFails[serverID]; reason != "" {
		return reason
	}
	return f.backupErr
}

// Backups returns copies of the archives the fake holds for serverID.
func (f *FakeRuntime) Backups(serverID string) []*agentpb.BackupInfo {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]*agentpb.BackupInfo, 0, len(f.backups[serverID]))
	for _, b := range f.backups[serverID] {
		out = append(out, cloneBackup(b))
	}
	return out
}

// SetBackupPending makes later backups start PENDING and land — READY, or
// FAILED under SetBackupFailure — after lists ListBackups calls, or never when
// lists is negative: an archiver that takes its time, or one that hangs. 0
// makes them land at once again.
func (f *FakeRuntime) SetBackupPending(lists int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.backupPending = lists
}

// FailNextPower makes the next n power actions of kind fail with Unavailable,
// then lets them through.
func (f *FakeRuntime) FailNextPower(action agentpb.PowerAction, n int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.powerFailN == nil {
		f.powerFailN = map[agentpb.PowerAction]int{}
	}
	f.powerFailN[action] = n
}

// SetListBackupsHook runs fn at the start of every later ListBackups (nil
// clears it) — inside the window a caller spends waiting on the node.
func (f *FakeRuntime) SetListBackupsHook(fn func(serverID string)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.listBackupsHook = fn
}

// SetRemoveHook runs fn at the start of every later Remove (nil clears it).
func (f *FakeRuntime) SetRemoveHook(fn func(serverID string, deleteData bool)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.removeHook = fn
}

// ApplyConfig records the rendered files in memory (no real volume in the fake)
// and writes them into the fake data dir so they show up in the file listing.
func (f *FakeRuntime) ApplyConfig(_ context.Context, serverID string, files map[string]string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.configs == nil {
		f.configs = make(map[string]map[string]string)
	}
	f.configs[serverID] = files
	t := f.tree(serverID)
	for p, content := range files {
		if fp := fakePath(p); fp != fakeDataRoot {
			f.putFile(t, fp, []byte(content))
		}
	}
	return nil
}

// --- files ---------------------------------------------------------------
//
// The fake keeps a real (in-memory) data dir per server, seeded with a config
// file and a saves folder, so the file API behaves the way it does against a
// node: an upload appears in the listing, a delete removes it, a folder delete
// takes its contents. Before this the file ops were no-ops that always listed
// the same two entries, which made the Files tab impossible to exercise against
// the fake stack (#287).

const fakeDataRoot = "/data"

type fakeFile struct {
	entry *agentpb.FileEntry
	data  []byte
}

// fakePath maps any client path onto the logical data root the way the docker
// runtime's safePath does: "" and "." are the root, relative paths hang off it,
// and Windows separators are normalized.
func fakePath(p string) string {
	p = strings.ReplaceAll(p, "\\", "/")
	if p == "" || p == "." {
		return fakeDataRoot
	}
	if !strings.HasPrefix(p, "/") {
		p = fakeDataRoot + "/" + p
	}
	p = path.Clean(p)
	if p != fakeDataRoot && !strings.HasPrefix(p, fakeDataRoot+"/") {
		p = fakeDataRoot + p
	}
	return p
}

// tree returns the server's file map, seeding it on first touch. Callers hold f.mu.
func (f *FakeRuntime) tree(serverID string) map[string]*fakeFile {
	if f.files == nil {
		f.files = make(map[string]map[string]*fakeFile)
	}
	t, ok := f.files[serverID]
	if !ok {
		t = make(map[string]*fakeFile)
		f.files[serverID] = t
		f.putFile(t, fakeDataRoot+"/server.cfg", []byte("# fake content for "+fakeDataRoot+"/server.cfg\nkey=value\n"))
		f.putDir(t, fakeDataRoot+"/saves")
		f.putFile(t, fakeDataRoot+"/saves/world.sav", make([]byte, 2048))
	}
	return t
}

// putDir records a directory and every ancestor below the root. Callers hold f.mu.
func (f *FakeRuntime) putDir(t map[string]*fakeFile, p string) {
	for cur := p; cur != fakeDataRoot && cur != "/" && cur != "."; cur = path.Dir(cur) {
		if _, ok := t[cur]; ok {
			continue
		}
		t[cur] = &fakeFile{entry: &agentpb.FileEntry{Name: path.Base(cur), Path: cur, IsDir: true, ModUnixMs: nowMs()}}
	}
}

// putFile records a file (creating its parents) and its bytes. Callers hold f.mu.
func (f *FakeRuntime) putFile(t map[string]*fakeFile, p string, data []byte) {
	f.putDir(t, path.Dir(p))
	t[p] = &fakeFile{
		entry: &agentpb.FileEntry{Name: path.Base(p), Path: p, Size: int64(len(data)), ModUnixMs: nowMs()},
		data:  data,
	}
}

func (f *FakeRuntime) ListFiles(_ context.Context, serverID string, p string) ([]*agentpb.FileEntry, error) {
	dir := fakePath(p)
	f.mu.Lock()
	defer f.mu.Unlock()
	t := f.tree(serverID)
	if dir != fakeDataRoot {
		d, ok := t[dir]
		if !ok || !d.entry.IsDir {
			return nil, fmt.Errorf("fake: %s: not a directory", p)
		}
	}
	var out []*agentpb.FileEntry
	for k, ff := range t {
		if path.Dir(k) == dir {
			out = append(out, ff.entry)
		}
	}
	// Folders first, then by name — the order an operator expects of a listing.
	sort.Slice(out, func(i, j int) bool {
		if out[i].IsDir != out[j].IsDir {
			return out[i].IsDir
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}

func (f *FakeRuntime) ReadFile(_ context.Context, serverID string, p string, _ int64) ([]byte, int64, bool, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fileErr != nil {
		return nil, 0, false, false, fileFailure("read", p, f.fileErr)
	}
	ff, ok := f.tree(serverID)[fakePath(p)]
	if !ok || ff.entry.IsDir {
		return nil, 0, false, false, fileFailure("read", p, fmt.Errorf("fake: %s: %w", p, fs.ErrNotExist))
	}
	return ff.data, int64(len(ff.data)), false, false, nil
}

// StatFile reports the size of a seeded file, so the fake Agent announces a
// total on its first chunk exactly as the real one does.
func (f *FakeRuntime) StatFile(_ context.Context, serverID string, p string) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fileErr != nil {
		return 0, fileFailure("read", p, f.fileErr)
	}
	ff, ok := f.tree(serverID)[fakePath(p)]
	if !ok || ff.entry.IsDir {
		return 0, fileFailure("read", p, fmt.Errorf("fake: %s: %w", p, fs.ErrNotExist))
	}
	return int64(len(ff.data)), nil
}

func (f *FakeRuntime) DownloadFile(_ context.Context, serverID string, p string, w io.Writer) error {
	data, _, _, _, err := f.ReadFile(context.Background(), serverID, p, 0)
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

// MovePath renames a file or a whole subtree; CopyPath duplicates one.
func (f *FakeRuntime) MovePath(_ context.Context, serverID string, src, dst string) error {
	return f.transplant(serverID, src, dst, true)
}

func (f *FakeRuntime) CopyPath(_ context.Context, serverID string, src, dst string) error {
	return f.transplant(serverID, src, dst, false)
}

func (f *FakeRuntime) transplant(serverID, src, dst string, move bool) error {
	op := "copy"
	if move {
		op = "move"
	}
	s, d := fakePath(src), fakePath(dst)
	if s == fakeDataRoot || d == fakeDataRoot {
		return badPath("fake: cannot move the data root")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fileErr != nil {
		return fileFailure(op, src, f.fileErr)
	}
	t := f.tree(serverID)
	if _, ok := t[s]; !ok {
		return fileFailure(op, src, fmt.Errorf("fake: %s: %w", src, fs.ErrNotExist))
	}
	moved := make(map[string]*fakeFile)
	for k, ff := range t {
		if k != s && !strings.HasPrefix(k, s+"/") {
			continue
		}
		nk := d + strings.TrimPrefix(k, s)
		moved[nk] = &fakeFile{
			entry: &agentpb.FileEntry{Name: path.Base(nk), Path: nk, IsDir: ff.entry.IsDir, Size: ff.entry.Size, ModUnixMs: nowMs()},
			data:  append([]byte(nil), ff.data...),
		}
		if move {
			delete(t, k)
		}
	}
	f.putDir(t, path.Dir(d))
	for k, ff := range moved {
		t[k] = ff
	}
	return nil
}

func (f *FakeRuntime) ZipFiles(_ context.Context, _ string, paths []string, w io.Writer) error {
	zw := zip.NewWriter(w)
	for _, p := range paths {
		fw, err := zw.Create(strings.TrimPrefix(p, "/"))
		if err != nil {
			return err
		}
		_, _ = fw.Write([]byte("fake content for " + p + "\n"))
	}
	return zw.Close()
}

// CreateBackup ignores the backup globs: the fake stores no data dir, so there
// is nothing to filter. Tests that care about the resolved globs assert on the
// request the Panel sends.
func (f *FakeRuntime) CreateBackup(_ context.Context, serverID, _, name string, _, _ []string) (*agentpb.BackupInfo, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.backups == nil {
		f.backups = make(map[string][]*agentpb.BackupInfo)
	}
	if name == "" {
		name = "backup"
	}
	b := &agentpb.BackupInfo{Id: fmt.Sprintf("%d__%s", nowMs(), name), Name: name, Size: 1024, CreatedUnixMs: nowMs()}
	switch {
	case f.backupPending != 0:
		b.State = agentpb.BackupState_BACKUP_STATE_PENDING
		if f.pendingLeft == nil {
			f.pendingLeft = map[string]int{}
		}
		f.pendingLeft[b.Id] = f.backupPending
	case f.backupFailure(serverID) != "":
		b.State, b.Error = agentpb.BackupState_BACKUP_STATE_FAILED, f.backupFailure(serverID)
	}
	f.backups[serverID] = append(f.backups[serverID], b)
	return cloneBackup(b), nil
}

func (f *FakeRuntime) ListBackups(_ context.Context, serverID, _ string) ([]*agentpb.BackupInfo, error) {
	f.mu.Lock()
	hook := f.listBackupsHook
	f.mu.Unlock()
	if hook != nil {
		hook(serverID)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]*agentpb.BackupInfo, 0, len(f.backups[serverID]))
	for _, b := range f.backups[serverID] {
		if left, pending := f.pendingLeft[b.Id]; pending && left > 0 {
			if left--; left == 0 {
				delete(f.pendingLeft, b.Id)
				b.State = agentpb.BackupState_BACKUP_STATE_UNSPECIFIED
				if reason := f.backupFailure(serverID); reason != "" {
					b.State, b.Error = agentpb.BackupState_BACKUP_STATE_FAILED, reason
				}
			} else {
				f.pendingLeft[b.Id] = left
			}
		}
		out = append(out, cloneBackup(b))
	}
	return out, nil
}

func (f *FakeRuntime) recordRestore(serverID, how, id string) (failure string, events []*agentpb.RestoreEvent, gate <-chan struct{}, delay time.Duration, size int64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.restores == nil {
		f.restores = make(map[string][]string)
	}
	f.restores[serverID] = append(f.restores[serverID], how+":"+id)
	for _, b := range f.backups[serverID] {
		if b.Id == id {
			size = b.Size
		}
	}
	return f.restoreErr, f.restoreEvents, f.restoreGate, f.installDelay, size
}

// Restores reports every restore the fake was asked for on serverID, in order,
// each as "stream:<backup id>" or "unary:<backup id>".
func (f *FakeRuntime) Restores(serverID string) []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.restores[serverID]...)
}

// RestoreBackup is the unary restore an old Panel calls — and the one a new
// Panel falls back to against an Agent without the stream.
// It waits on the restore gate too, so a test can watch the Panel's
// indeterminate meter while an old Agent's restore is still in flight.
func (f *FakeRuntime) RestoreBackup(ctx context.Context, serverID, _, id string) error {
	failure, _, gate, _, _ := f.recordRestore(serverID, "unary", id)
	if gate != nil {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-gate:
		}
	}
	if failure != "" {
		return fmt.Errorf("%s", failure)
	}
	return nil
}

// RestoreBackupStream emits the configured events (or a default opening →
// extracting ×3 → applying → done sequence over the archive's recorded size,
// each step lingering for the install delay so the fake-live stack's meter is
// watchable), waits on the gate, then fails or succeeds as configured.
func (f *FakeRuntime) RestoreBackupStream(ctx context.Context, serverID, _, id string, emit func(*agentpb.RestoreEvent) error) error {
	failure, events, gate, delay, size := f.recordRestore(serverID, "stream", id)
	if events == nil {
		events = []*agentpb.RestoreEvent{
			{Phase: restorePhaseOpening},
			{Phase: restorePhaseExtracting, BytesTotal: size},
			{Phase: restorePhaseExtracting, BytesDone: size / 2, BytesTotal: size, Entry: "save/world.db"},
			{Phase: restorePhaseExtracting, BytesDone: size, BytesTotal: size, Entry: "save/world.db"},
			{Phase: restorePhaseApplying, BytesDone: size, BytesTotal: size},
		}
		if failure == "" {
			events = append(events, &agentpb.RestoreEvent{Phase: restorePhaseDone, BytesDone: size, BytesTotal: size})
		}
	}
	for _, ev := range events {
		if delay > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay):
			}
		}
		if err := emit(ev); err != nil {
			return err
		}
	}
	if gate != nil {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-gate:
		}
	}
	if failure != "" {
		return fmt.Errorf("%s", failure)
	}
	return nil
}

func (f *FakeRuntime) ApplyNodeConfig(_ context.Context, cfg *agentpb.NodeConfig, verify bool) (bool, string) {
	if cfg == nil {
		return true, "no config"
	}
	target := cfg.GetBackupTarget()
	if target == "" {
		target = "local"
	}
	// The verify flag is echoed so handler tests can assert which path set it.
	return true, fmt.Sprintf("fake: primary=%s replication=%t verify=%t", target,
		cfg.GetReplicateToSftp() || cfg.GetReplicateToSmb(), verify)
}

func (f *FakeRuntime) ReplicateBackups(_ context.Context, serverID, _ string) (int32, int32, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return int32(len(f.backups[serverID])), 0, nil
}

func (f *FakeRuntime) DeleteBackup(_ context.Context, serverID, _, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	kept := f.backups[serverID][:0]
	for _, b := range f.backups[serverID] {
		if b.Id != id {
			kept = append(kept, b)
		}
	}
	f.backups[serverID] = kept
	return nil
}

func (f *FakeRuntime) MakeDir(_ context.Context, serverID string, p string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fileErr != nil {
		return fileFailure("mkdir", p, f.fileErr)
	}
	f.putDir(f.tree(serverID), fakePath(p))
	return nil
}

func (f *FakeRuntime) WriteFile(_ context.Context, serverID string, p string, content []byte) error {
	fp := fakePath(p)
	if fp == fakeDataRoot {
		return badPath("fake: cannot write the data root")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fileErr != nil {
		return fileFailure("write", p, f.fileErr)
	}
	f.putFile(f.tree(serverID), fp, append([]byte(nil), content...))
	return nil
}

// DeletePaths removes each path and, for a folder, everything under it. The
// data root itself is skipped, the way the docker runtime skips it.
func (f *FakeRuntime) DeletePaths(_ context.Context, serverID string, paths []string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fileErr != nil {
		return fileFailure("delete", strings.Join(paths, ", "), f.fileErr)
	}
	t := f.tree(serverID)
	for _, p := range paths {
		fp := fakePath(p)
		if fp == fakeDataRoot {
			continue
		}
		if _, ok := t[fp]; !ok {
			// Wrapped, not flattened: the gRPC boundary classifies it as a
			// NotFound exactly as it does the real runtime's os error.
			return fileFailure("delete", p, fmt.Errorf("fake: delete %s: %w", p, fs.ErrNotExist))
		}
		for k := range t {
			if k == fp || strings.HasPrefix(k, fp+"/") {
				delete(t, k)
			}
		}
	}
	return nil
}

// InstallScripts returns the install script of each pass run against serverID,
// oldest first.
func (f *FakeRuntime) InstallScripts(serverID string) []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.installScripts[serverID]...)
}

// HoldDataDir simulates a container that still has serverID's data dir
// mounted, in the given Docker state ("running", "exited", "paused", …) — the
// game container a pre-update stop did not account for (#351). It survives
// power actions, the way an untracked container does. The next install pass
// sees it exactly as the Docker runtime's guard would: a live holder refuses
// the pass and no install container is run (no entry in InstallScripts); a
// stopped one is removed, with a console line, and the pass proceeds.
func (f *FakeRuntime) HoldDataDir(serverID, name, state string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.holders == nil {
		f.holders = make(map[string][]dataDirHolder)
	}
	id := fmt.Sprintf("%064x", len(f.holders[serverID])+1)
	f.holders[serverID] = append(f.holders[serverID], dataDirHolder{ID: id, Name: name, State: container.ContainerState(state)})
}

// errFakePassReported is how a fake pass says it already emitted its own
// Failed event (a data-dir refusal, WithFakeInstallFailure). Install then ends
// without a second one — the stream has said all there is to say.
var errFakePassReported = errors.New("fake: install pass failure already reported")

// Install runs through the same recovery as the Docker runtime
// (runInstallWithRecovery): each pass is simulated by installPass, and the
// real staging-file scanner and cleanup run over the fake's on-disk data dir
// (WithFakeDataDir) — so a test seeds an orphaned `…~RF<hex>.TMP` under
// DataDir(id) and scripts the passes' SteamCMD verdicts with
// WithFakeInstallOutcomes. Without a data dir there is nothing to scan.
func (f *FakeRuntime) Install(ctx context.Context, req *agentpb.InstallServerRequest, emit func(*agentpb.InstallEvent) error) error {
	// The same gate as the Docker runtime: a START/RESTART arriving while the
	// pass runs is refused (installgate.go).
	// Released on the verdict, before Install returns, exactly as there.
	leave := f.installs.enter(req.ServerId)
	defer leave()
	emit = releaseOnVerdict(emit, leave)

	passes := 0
	failure, err := runInstallWithRecovery(ctx, func(ctx context.Context) (string, error) {
		passes++
		return f.installPass(ctx, req, passes == 1, emit)
	}, hostStagingTree{root: f.DataDir(req.ServerId)}, func(line string) { _ = emit(sysLine(line)) }, time.Now, noRetryReason(req))
	switch {
	case errors.Is(err, errFakePassReported):
		return nil
	case err != nil:
		return err
	}
	f.setState(req.ServerId, agentpb.ServerState_SERVER_STATE_OFFLINE)
	if failure != "" {
		return emit(&agentpb.InstallEvent{Event: &agentpb.InstallEvent_Failed{Failed: failure}})
	}
	return emit(&agentpb.InstallEvent{Event: &agentpb.InstallEvent_Completed{Completed: true}})
}

// installPass simulates one install container: the data-dir guard, then the
// SteamCMD output, ending in this pass's scripted verdict (see
// WithFakeInstallOutcomes). The verdict is read out of the emitted lines by the
// same steamInstallOutcome the Docker runtime uses.
func (f *FakeRuntime) installPass(ctx context.Context, req *agentpb.InstallServerRequest, first bool, emit func(*agentpb.InstallEvent) error) (string, error) {
	f.mu.Lock()
	installName := containerName(req.ServerId) + "_install"
	plan := planDataDirHolders(f.holders[req.ServerId], installName)
	if len(plan.refuse) > 0 {
		f.mu.Unlock()
		// Untouched only before any pass has run, as on the Docker runtime.
		ev := &agentpb.InstallEvent{Event: &agentpb.InstallEvent_Failed{Failed: dataDirRefusal(plan.refuse)}}
		if first {
			ev = untouchedFailure(dataDirRefusal(plan.refuse))
		}
		if err := emit(ev); err != nil {
			return "", err
		}
		return "", errFakePassReported
	}
	delete(f.holders, req.ServerId)
	// The Docker runtime's guard removes the server's stopped game container
	// before the pass (#362), so after a reinstall or update pass the node has no
	// container for the server until the next start creates one. The fake models
	// only that half: where the real guard refuses a pass over a live game
	// container, the fake installs anyway and keeps a running server's
	// container. The pass ends by setting the server OFFLINE, so that kept
	// container reads `exited` as soon as the pass ends, and a retry pass then
	// deletes it. A test that needs the refusal holds the dir explicitly with
	// HoldDataDir.
	if f.states[req.ServerId] != agentpb.ServerState_SERVER_STATE_RUNNING {
		delete(f.containers, req.ServerId)
	}
	f.mu.Unlock()
	for _, h := range plan.remove {
		if err := emit(sysLine(dataDirRemovalNote(h, req.ServerId, installName))); err != nil {
			return "", err
		}
	}

	f.mu.Lock()
	if f.installScripts == nil {
		f.installScripts = make(map[string][]string)
	}
	pass := len(f.installScripts[req.ServerId])
	f.installScripts[req.ServerId] = append(f.installScripts[req.ServerId], req.InstallScript)
	failure := f.installErr
	delay := f.installDelay
	verdict := ""
	if pass < len(f.installOutcomes) {
		verdict = f.installOutcomes[pass]
	}
	f.mu.Unlock()
	f.setState(req.ServerId, agentpb.ServerState_SERVER_STATE_INSTALLING)
	if failure != "" {
		f.setState(req.ServerId, agentpb.ServerState_SERVER_STATE_OFFLINE)
		if err := emit(&agentpb.InstallEvent{Event: &agentpb.InstallEvent_Failed{Failed: failure}}); err != nil {
			return "", err
		}
		return "", errFakePassReported
	}
	steps := []string{
		"Redirecting stderr to console",
		"[  0%] Connecting anonymously to Steam Public...",
		"[ 50%] Downloading update (depot)...",
		"[100%] Install of " + req.ServerId + " complete",
	}
	if verdict != "" {
		steps = append(steps[:len(steps)-1], verdict)
	}
	var steamErr string
	for i, line := range steps {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		if delay > 0 {
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-time.After(delay):
			}
		}
		steamErr = steamInstallOutcome(steamErr, line)
		if err := emit(&agentpb.InstallEvent{Event: &agentpb.InstallEvent_LogLine{LogLine: line}}); err != nil {
			return "", err
		}
		if err := emit(&agentpb.InstallEvent{Event: &agentpb.InstallEvent_Progress{Progress: int32((i + 1) * 100 / len(steps))}}); err != nil {
			return "", err
		}
	}
	if steamErr == "" {
		// A pass that landed leaves the build it pulled in the manifest (#392).
		f.mu.Lock()
		f.writeAppManifestLocked(req.ServerId, req.GetEnv())
		f.mu.Unlock()
	}
	return steamErr, nil
}

// DataDir is the real on-disk directory the orphan recovery scans for
// serverID, when the fake was built WithFakeDataDir ("" otherwise). A test
// seeds staging files there; the fake runs the real scanner over it.
func (f *FakeRuntime) DataDir(serverID string) string {
	if f.dataDir == "" {
		return ""
	}
	return filepath.Join(f.dataDir, serverID)
}

func (f *FakeRuntime) Power(_ context.Context, serverID string, action agentpb.PowerAction) (agentpb.ServerState, error) {
	if action == agentpb.PowerAction_POWER_ACTION_START || action == agentpb.PowerAction_POWER_ACTION_RESTART {
		if err := f.installs.check(serverID); err != nil {
			return agentpb.ServerState_SERVER_STATE_UNSPECIFIED, err
		}
	}
	f.mu.Lock()
	reason, failing := f.powerErrs[action]
	perr := f.powerFailures[action]
	if n := f.powerFailN[action]; n > 0 {
		f.powerFailN[action] = n - 1
		reason, failing = "the node did not answer", true
	}
	f.mu.Unlock()
	if perr != nil {
		return agentpb.ServerState_SERVER_STATE_UNSPECIFIED, perr
	}
	if failing {
		return agentpb.ServerState_SERVER_STATE_UNSPECIFIED, grpcstatus.Error(codes.Unavailable, reason)
	}
	var st agentpb.ServerState
	switch action {
	case agentpb.PowerAction_POWER_ACTION_START, agentpb.PowerAction_POWER_ACTION_RESTART:
		st = agentpb.ServerState_SERVER_STATE_RUNNING
	case agentpb.PowerAction_POWER_ACTION_STOP, agentpb.PowerAction_POWER_ACTION_KILL:
		st = agentpb.ServerState_SERVER_STATE_OFFLINE
	default:
		return agentpb.ServerState_SERVER_STATE_UNSPECIFIED, fmt.Errorf("agent: unknown power action %v", action)
	}
	f.mu.Lock()
	hook := f.powerHook
	f.mu.Unlock()
	if hook != nil {
		hook(serverID, action)
	}
	f.setState(serverID, st)
	f.mu.Lock()
	if f.runs == nil {
		f.runs = make(map[string]int)
	}
	f.runs[serverID]++
	if st == agentpb.ServerState_SERVER_STATE_RUNNING {
		// A start or restart is an operator action, which arms a fresh watchdog
		// with a clean restart count; a stop or kill leaves the count standing.
		delete(f.watchdog, serverID)
		if f.containers == nil {
			f.containers = make(map[string]bool)
		}
		f.containers[serverID] = true
	}
	f.mu.Unlock()
	return st, nil
}

// SimulateWatchdogRestart plays the Agent's crash watchdog restarting a server
// on its own: the restart count Status reports goes up by one and is stamped
// now, the server comes back running, and the run moves on (an open console
// stream ends, as Docker's follow does when the crashed container stops). The
// Panel never asked for it, which is the point — it is the restart the Panel
// can only learn about by diffing the count. An operator start or restart
// resets the count, as a fresh watchdog does on the Docker runtime.
func (f *FakeRuntime) SimulateWatchdogRestart(serverID string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.watchdog == nil {
		f.watchdog = make(map[string]fakeWatchdog)
	}
	w := f.watchdog[serverID]
	w.restarts++
	w.lastMs = nowMs()
	f.watchdog[serverID] = w
	f.states[serverID] = agentpb.ServerState_SERVER_STATE_RUNNING
	if f.runs == nil {
		f.runs = make(map[string]int)
	}
	f.runs[serverID]++
}

// run returns the server's current run number (see runs).
func (f *FakeRuntime) run(serverID string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.runs[serverID]
}

func (f *FakeRuntime) Status(_ context.Context, serverID string) (*agentpb.ServerStatus, error) {
	st := f.getState(serverID)
	status := &agentpb.ServerStatus{ServerId: serverID, State: st}
	// A crashed fake server reports the exit code a real one would, so the
	// Panel's crash notice can be exercised without a Windows node: 0xC0000135
	// is STATUS_DLL_NOT_FOUND, the case that made #280 expensive.
	if st == agentpb.ServerState_SERVER_STATE_CRASHED {
		status.LastExitCode, status.ExitCodeKnown = 3221225781, true
	}
	f.mu.Lock()
	w := f.watchdog[serverID]
	f.mu.Unlock()
	status.WatchdogRestarts, status.LastWatchdogRestartUnixMs = w.restarts, w.lastMs
	// A running server with a "log" player query reports its roster, as the
	// Docker runtime attaches its sampled one, so the Panel's reconciler sees
	// the join and leave drill triggers.
	if st == agentpb.ServerState_SERVER_STATE_RUNNING {
		if players, cap, known, names := f.fakeRoster(serverID, time.Now()); known {
			status.LastStats = &agentpb.ResourceStats{
				ServerId: serverID, Players: players, MaxPlayers: cap, PlayersKnown: true, OnlinePlayers: names,
			}
		}
	}
	return status, nil
}

func (f *FakeRuntime) StreamConsole(ctx context.Context, serverID string, tail int32, emit func(*agentpb.ConsoleLine) error) error {
	for i := int32(0); i < tail; i++ {
		if err := emit(&agentpb.ConsoleLine{
			ServerId: serverID, TsUnixMs: nowMs(), Stream: "stdout",
			Text: fmt.Sprintf("[replay %d] historical console line", i+1),
		}); err != nil {
			return err
		}
	}
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	n := 0
	started := f.run(serverID)
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if f.run(serverID) != started {
				return nil // the container this follow was attached to is gone
			}
			n++
			if err := emit(&agentpb.ConsoleLine{
				ServerId: serverID, TsUnixMs: nowMs(), Stream: "stdout",
				Text: fmt.Sprintf("INFO  world tick stabilized (sample %d)", n),
			}); err != nil {
				return err
			}
		}
	}
}

// SendCommand accepts anything and does nothing with it, except the drill
// triggers: console commands that make the fake do what a real node does on
// its own, so every state the Panel reacts to — and every push alert — can be
// produced by hand on the fake-live stack. They exist only here; the Docker
// runtime sends a console command to the game.
//
//   - "crash" drops the server into the crashed state (exit 0xC0000135).
//   - "watchdog" plays the crash watchdog restarting the server on its own
//     (SimulateWatchdogRestart): the healed and crash-loop alerts.
//   - "join <name>" and "leave <name>" add a player to or remove one from the
//     server's roster, which a "log"-query spec reports through Status: the
//     player-joined alert.
//   - "backupfail <reason>" makes this server's backups land FAILED with the
//     reason, and "backupfail off" lets them succeed again: the
//     backup-failed alert.
//   - "runtime down" makes the node report its container runtime unreachable,
//     so the Panel reads it partial, and "runtime up" brings it back: the
//     node-partial alert. It is node-wide, sent through any server's console.
func (f *FakeRuntime) SendCommand(_ context.Context, serverID string, cmd string) error {
	verb, arg, _ := strings.Cut(strings.TrimSpace(cmd), " ")
	arg = strings.TrimSpace(arg)
	switch verb {
	case "crash":
		f.setState(serverID, agentpb.ServerState_SERVER_STATE_CRASHED)
	case "watchdog":
		f.SimulateWatchdogRestart(serverID)
	case "join":
		if arg != "" {
			f.rosterJoin(serverID, arg)
		}
	case "leave":
		if arg != "" {
			f.rosterLeave(serverID, arg)
		}
	case "backupfail":
		f.mu.Lock()
		if f.backupFails == nil {
			f.backupFails = make(map[string]string)
		}
		if arg == "" || arg == "off" {
			delete(f.backupFails, serverID)
		} else {
			f.backupFails[serverID] = arg
		}
		f.mu.Unlock()
	case "runtime":
		switch arg {
		case "down":
			f.mu.Lock()
			f.runtimeDown = true
			f.mu.Unlock()
		case "up":
			f.mu.Lock()
			f.runtimeDown = false
			f.mu.Unlock()
		}
	}
	return nil
}

func (f *FakeRuntime) StreamStats(ctx context.Context, serverID string, intervalMs int32, emit func(*agentpb.ResourceStats) error) error {
	if intervalMs < 100 {
		intervalMs = 500
	}
	ticker := time.NewTicker(time.Duration(intervalMs) * time.Millisecond)
	defer ticker.Stop()
	start := time.Now()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			players, cap, known, names := f.fakeRoster(serverID, start)
			if err := emit(&agentpb.ResourceStats{
				ServerId: serverID, TsUnixMs: nowMs(),
				CpuPercent: 34.0, MemoryUsedMb: 6200, MemoryLimitMb: 16384,
				NetRxBytes: 1024, NetTxBytes: 2048,
				UptimeSeconds: int64(time.Since(start).Seconds()), DiskUsedMb: 512,
				Players: players, MaxPlayers: cap, PlayersKnown: known, OnlinePlayers: names,
			}); err != nil {
				return err
			}
		}
	}
}

func nowMs() int64 { return time.Now().UnixMilli() }
