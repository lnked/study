package runner

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

// This opt-in test only executes these fixtures via Docker, never on the host.
func TestDocker(t *testing.T) {
	if os.Getenv("STUDY_TEST_RUNNER") != "true" {
		t.Skip("set STUDY_TEST_RUNNER=true with the sandbox image built")
	}
	t.Setenv("STUDY_ISOLATION_SENTINEL", "host-only")
	startup, stop := context.WithTimeout(t.Context(), 10*time.Second)
	defer stop()
	d, err := NewDocker(startup)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	containers := func(t *testing.T, all bool) string {
		t.Helper()
		ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
		defer cancel()
		flags := "-q"
		if all {
			flags = "-aq"
		}
		ids, err := d.command(ctx, "container", "ls", flags, "--filter", "label="+d.owner).Output()
		if err != nil {
			t.Fatal("unable to verify cleanup")
		}
		return strings.TrimSpace(string(ids))
	}
	checkClean := func(t *testing.T) {
		t.Helper()
		if containers(t, true) != "" {
			t.Fatal("job container remains")
		}
	}
	const loop = "package main\nfunc main(){for{}}"
	for _, tc := range []struct{ name, source, status, output string }{
		{"isolation", `package main
import ("fmt";"os";"strings")
func main(){
 if os.Getuid()!=65532||os.Getenv("STUDY_ISOLATION_SENTINEL")!=""||os.Getenv("HTTP_PROXY")!=""{panic("unexpected environment")}
 if os.WriteFile("/supervisor-test",nil,0600)==nil{panic("writable root")}
 if routes,err:=os.ReadFile("/proc/net/route");err!=nil||strings.Contains(strings.TrimSpace(string(routes)),"\n"){panic("unexpected IPv4 route")}
 routes,err:=os.ReadFile("/proc/net/ipv6_route")
 if err!=nil&&!os.IsNotExist(err){panic("IPv6 routes unreadable")}
 for _,line:=range strings.Split(string(routes),"\n"){
  fields:=strings.Fields(line)
  if len(fields)>0&&fields[len(fields)-1]!="lo"{panic("unexpected IPv6 route")}
 }
 fmt.Fprintln(os.Stderr,"ignored")
 fmt.Println("hello")
}`, "ok", "hello\n"},
		{"library", "package library\nfunc F(){}", "compile_error", "expected package main"},
		{"compile", "package main\nfunc main(){missing()}", "compile_error", "missing"},
		{"panic", `package main
func main(){panic("failed")}`, "runtime_error", "failed"},
		{"untrusted-exit", `package main
import "os"
func main(){os.Exit(20)}`, "runtime_error", ""},
		{"timeout", loop, "timeout", ""},
		{"output", `package main
import ("fmt";"strings")
func main(){fmt.Print(strings.Repeat("x",16385))}`, "output_limit", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 18*time.Second)
			defer cancel()
			got, err := d.Run(ctx, Job{Source: tc.source})
			checkClean(t)
			if err != nil {
				t.Fatal(err)
			}
			if got.Status != tc.status || !strings.Contains(got.Output, tc.output) || tc.status == "ok" && got.Output != tc.output || len(got.Output) > MaxOutput {
				t.Fatalf("got %s %.180q, want %s %q", got.Status, got.Output, tc.status, tc.output)
			}
		})
	}
	t.Run("cancel", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 18*time.Second)
		defer cancel()
		done := make(chan error, 1)
		go func() { _, err := d.Run(ctx, Job{Source: loop}); done <- err }()
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case err := <-done:
				t.Fatalf("job finished before cancellation: %v", err)
			case <-ticker.C:
				if id := containers(t, false); id != "" {
					data, err := d.command(ctx, "container", "inspect", "--format", "{{json .HostConfig}}", id).Output()

					cancel()
					if err := <-done; !errors.Is(err, context.Canceled) {
						t.Fatalf("expected cancellation: %v", err)
					}
					checkClean(t)
					if err != nil {
						t.Fatal("unable to inspect sandbox")
					}
					assertIsolation(t, data)
					return
				}
			}
		}
	})
}

func assertIsolation(t *testing.T, data []byte) {
	t.Helper()
	var cfg struct {
		NetworkMode                                                         string
		NanoCpus, Memory, MemorySwap, PidsLimit                             int64
		ReadonlyRootfs, Privileged, AutoRemove                              bool
		Binds, VolumesFrom, CapAdd, CapDrop, SecurityOpt, DeviceCgroupRules []string
		Devices, DeviceRequests, Mounts                                     []json.RawMessage
		Tmpfs                                                               map[string]string
		LogConfig                                                           struct{ Type string }
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.NetworkMode != "none" || cfg.NanoCpus != 1_000_000_000 || cfg.Memory != 512<<20 || cfg.MemorySwap != cfg.Memory || cfg.PidsLimit != 64 {
		t.Errorf("wrong limits: network=%s cpu=%d memory=%d swap=%d pids=%d", cfg.NetworkMode, cfg.NanoCpus, cfg.Memory, cfg.MemorySwap, cfg.PidsLimit)
	}
	if !cfg.ReadonlyRootfs || cfg.Privileged || !cfg.AutoRemove || cfg.LogConfig.Type != "none" || len(cfg.CapAdd) > 0 || !slices.Contains(cfg.CapDrop, "ALL") || !strings.Contains(strings.Join(cfg.SecurityOpt, ","), "no-new-privileges") {
		t.Errorf("unsafe permissions or logging: drop=%v security=%v", cfg.CapDrop, cfg.SecurityOpt)
	}
	if len(cfg.Binds)+len(cfg.VolumesFrom)+len(cfg.Devices)+len(cfg.DeviceRequests)+len(cfg.DeviceCgroupRules)+len(cfg.Mounts) != 0 || len(cfg.Tmpfs) != 1 || cfg.Tmpfs["/work"] != "rw,exec,nosuid,nodev,size=128m,mode=1777" {
		t.Errorf("unexpected mounts or devices: tmpfs=%v", cfg.Tmpfs)
	}
}

func TestUnsupportedEngine(t *testing.T) {
	caps := map[string]any{"OSType": "linux", "MemoryLimit": true, "SwapLimit": true, "PidsLimit": true, "CpuCfsQuota": true, "CpuCfsPeriod": true, "SecurityOptions": []string{"name=seccomp,profile=builtin"}}
	enabled := func() bool {
		data, err := json.Marshal(caps)
		if err != nil {
			t.Fatal(err)
		}
		return supported(data)
	}
	if !enabled() {
		t.Fatal("supported daemon rejected")
	}
	for key, value := range caps {
		caps[key] = nil
		if enabled() {
			t.Errorf("accepted missing %s", key)
		}
		caps[key] = value
	}
	caps["SecurityOptions"] = []string{"name=seccomp,profile=unconfined"}
	if enabled() {
		t.Fatal("accepted unconfined daemon")
	}
}
