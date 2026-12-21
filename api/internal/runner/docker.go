package runner

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

const imageTag = "study-sandbox:local"

var (
	unavailable = errors.New("sandbox unavailable")
	imageID     = regexp.MustCompile("^sha256:[0-9a-f]{64}$")
	containerID = regexp.MustCompile("^[0-9a-f]{64}$")
)

type Docker struct {
	binary, host, config, image, owner string
}

// The daemon can accept limit flags with only a warning on an unsupported
// host. Require Linux resource controls and the built-in seccomp profile.
func supported(info []byte) bool {
	var caps struct {
		OSType                                                       string
		MemoryLimit, SwapLimit, PidsLimit, CpuCfsQuota, CpuCfsPeriod bool
		SecurityOptions                                              []string
	}
	return json.Unmarshal(info, &caps) == nil && caps.OSType == "linux" && caps.MemoryLimit && caps.SwapLimit && caps.PidsLimit && caps.CpuCfsQuota && caps.CpuCfsPeriod && slices.Contains(caps.SecurityOptions, "name=seccomp,profile=builtin")
}

func NewDocker(ctx context.Context) (*Docker, error) {
	binary, err := exec.LookPath("docker")
	if err != nil {
		return nil, unavailable
	}
	// Consult the user's context only to locate the local socket. All other
	// commands run with an empty private config, including no proxy settings.
	host := os.Getenv("DOCKER_HOST")
	var out []byte
	if host == "" {
		out, err = exec.CommandContext(ctx, binary, "context", "inspect", "--format", "{{.Endpoints.docker.Host}}").Output()
		host = strings.TrimSpace(string(out))
	}
	if err != nil || !strings.HasPrefix(host, "unix:///") || !filepath.IsAbs(strings.TrimPrefix(host, "unix://")) {
		return nil, unavailable
	}
	config, err := os.MkdirTemp("", "study-docker-")
	if err != nil {
		return nil, unavailable
	}
	d := &Docker{binary: binary, config: config, host: host, owner: "study.worker=" + rand.Text()}
	out, err = d.command(ctx, "info", "--format", "{{json .}}").Output()
	if err != nil || !supported(out) {
		d.Close()
		return nil, unavailable
	}
	out, err = d.command(ctx, "image", "inspect", "--format", "{{.Id}}", imageTag).Output()
	d.image = strings.TrimSpace(string(out))
	if err != nil || !imageID.MatchString(d.image) {
		d.Close()
		return nil, unavailable
	}
	return d, nil
}

func (d *Docker) Close() { os.RemoveAll(d.config) }

func (d *Docker) command(ctx context.Context, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, d.binary, args...)
	cmd.Env = []string{"DOCKER_CONFIG=" + d.config, "HOME=" + d.config, "DOCKER_HOST=" + d.host}
	cmd.WaitDelay = time.Second
	return cmd
}

func (d *Docker) createArgs(label string) []string {
	return []string{"create", "--pull=never", "--rm", "--interactive", "--label", d.owner, "--label", label,
		"--network=none", "--user=65532:65532", "--read-only", "--cap-drop=ALL", "--security-opt=no-new-privileges",
		"--tmpfs=/work:rw,exec,nosuid,nodev,size=128m,mode=1777", "--log-driver=none",
		"--cpus=1", "--memory=512m", "--memory-swap=512m", "--pids-limit=64", "--ulimit=core=0:0", "--ulimit=nofile=256:256", "--ulimit=fsize=67108864:67108864", "--ipc=none", d.image}
}

// Use a fresh, unpredictable ownership label even when create failed before
// returning its ID. Never remove by a reused name or by image.
func (d *Docker) cleanup(label string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	list := func() ([]byte, error) {
		return d.command(ctx, "container", "ls", "-aq", "--no-trunc", "--filter", "label="+label).Output()
	}
	out, err := list()
	if err != nil {
		return unavailable
	}
	id := strings.TrimSpace(string(out))
	if id == "" {
		return nil
	}
	if !containerID.MatchString(id) {
		return unavailable
	}
	if d.command(ctx, "rm", "-f", id).Run() != nil {
		// --rm may have finished between the listing and the removal.
		if out, err = list(); err != nil || len(bytes.TrimSpace(out)) != 0 {
			return unavailable
		}
	}
	return nil
}

func (d *Docker) Run(ctx context.Context, input Job) (result Result, err error) {
	if ctx.Err() != nil {
		return Result{}, ctx.Err()
	}
	payload, err := input.payload()
	if err != nil {
		return Result{}, err
	}
	label := "study.runner=" + rand.Text()
	defer func() {
		if d.cleanup(label) != nil {
			result, err = Result{}, unavailable
		}
	}()
	// Do not interrupt create on client disconnect: collect the ID first, then
	// skip start and remove the stopped container using a separate context.
	createCtx, stop := context.WithTimeout(context.WithoutCancel(ctx), 6*time.Second)
	defer stop()
	raw, err := d.command(createCtx, d.createArgs(label)...).Output()
	id := strings.TrimSpace(string(raw))
	if err != nil || !containerID.MatchString(id) {
		return Result{}, unavailable
	}
	if ctx.Err() != nil {
		return Result{}, ctx.Err()
	}
	job, cancel := context.WithCancel(ctx)
	defer cancel()
	capture := &capture{cancel: cancel}
	cmd := d.command(job, "start", "--attach", "--interactive", id)
	cmd.Stdin = bytes.NewReader(payload)
	cmd.Stdout = capture.writer(true)
	cmd.Stderr = capture.writer(false)
	err = cmd.Run()
	switch {
	case capture.overflow:
		return Result{Status: "output_limit"}, nil
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return Result{Status: "timeout"}, nil
	case ctx.Err() != nil:
		return Result{}, ctx.Err()
	case err == nil:
		return Result{"ok", capture.stdout.String()}, nil
	}
	var exit *exec.ExitError
	if !errors.As(err, &exit) {
		return Result{}, unavailable
	}
	// Only the trusted image supervisor chooses these codes.
	switch exit.ExitCode() {
	case 20:
		return Result{"compile_error", capture.all.String()}, nil
	case 21:
		return Result{"runtime_error", capture.all.String()}, nil
	case 22:
		return Result{Status: "timeout"}, nil
	default:
		return Result{}, unavailable
	}
}

type capture struct {
	mu          sync.Mutex
	stdout, all bytes.Buffer
	cancel      context.CancelFunc
	overflow    bool
}
type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(p []byte) (int, error) { return f(p) }

func (c *capture) writer(stdout bool) writerFunc {
	return func(p []byte) (int, error) {
		c.mu.Lock()
		defer c.mu.Unlock()
		if len(p) > MaxOutput-c.all.Len() {
			c.overflow = true
			c.cancel()
			return len(p), nil
		}
		c.all.Write(p)
		if stdout {
			c.stdout.Write(p)
		}
		return len(p), nil
	}
}
