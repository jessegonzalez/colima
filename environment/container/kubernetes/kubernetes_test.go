package kubernetes

import (
	"context"
	"io"
	"os"
	"reflect"
	"testing"

	"github.com/abiosoft/colima/config"
	"github.com/abiosoft/colima/environment"
)

type mockGuestActions struct {
	environment.GuestActions
	lastRunArgs []string
	runOutput   string
	envMap      map[string]string
}

func (m *mockGuestActions) Run(args ...string) error {
	m.lastRunArgs = args
	return nil
}

func (m *mockGuestActions) RunOutput(args ...string) (string, error) {
	return m.runOutput, nil
}

func (m *mockGuestActions) Get(key string) string {
	return m.envMap[key]
}

func (m *mockGuestActions) RunQuiet(args ...string) error {
	return nil
}

// Implement other methods to satisfy the interface if necessary, or just embed.
// Since we only use Run, RunOutput, and Get, this should be enough if we use a struct that embeds the interface.

func TestKubernetesContainerCleanup(t *testing.T) {
	tests := []struct {
		name         string
		runtime      string
		containerIDs string
		action       func(c kubernetesRuntime) error
		wantArgs     []string
	}{
		{
			name:         "deleteAllContainers docker",
			runtime:      "docker",
			containerIDs: "k8s_id1\nk8s_id2",
			action:       func(c kubernetesRuntime) error { return c.deleteAllContainers() },
			wantArgs:     []string{"sudo", "docker", "rm", "-f", "k8s_id1", "k8s_id2"},
		},
		{
			name:         "stopAllContainers docker",
			runtime:      "docker",
			containerIDs: "k8s_id1\nk8s_id2",
			action:       func(c kubernetesRuntime) error { return c.stopAllContainers() },
			wantArgs:     []string{"sudo", "docker", "kill", "k8s_id1", "k8s_id2"},
		},
		{
			name:         "deleteAllContainers containerd",
			runtime:      "containerd",
			containerIDs: "id1 id2",
			action:       func(c kubernetesRuntime) error { return c.deleteAllContainers() },
			wantArgs:     []string{"sudo", "nerdctl", "-n", "k8s.io", "rm", "-f", "id1", "id2"},
		},
		{
			name:         "stopAllContainers containerd",
			runtime:      "containerd",
			containerIDs: "id1 id2",
			action:       func(c kubernetesRuntime) error { return c.stopAllContainers() },
			wantArgs:     []string{"sudo", "nerdctl", "-n", "k8s.io", "kill", "id1", "id2"},
		},
		{
			name:         "deleteAllContainers with injection",
			runtime:      "docker",
			containerIDs: "k8s_id1;touch /tmp/pwned",
			action:       func(c kubernetesRuntime) error { return c.deleteAllContainers() },
			wantArgs:     []string{"sudo", "docker", "rm", "-f", "k8s_id1;touch", "/tmp/pwned"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &mockGuestActions{
				runOutput: tt.containerIDs,
				envMap:    map[string]string{environment.ContainerRuntimeKey: tt.runtime},
			}
			c := kubernetesRuntime{
				guest: mock,
			}

			err := tt.action(c)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !reflect.DeepEqual(mock.lastRunArgs, tt.wantArgs) {
				t.Errorf("got args %v, want %v", mock.lastRunArgs, tt.wantArgs)
			}
		})
	}
}

// Mock other required methods to avoid nil pointer dereference if they are called
func (m *mockGuestActions) Start(ctx context.Context, conf config.Config) error { return nil }
func (m *mockGuestActions) Stop(ctx context.Context, force bool) error          { return nil }
func (m *mockGuestActions) Restart(ctx context.Context) error                  { return nil }
func (m *mockGuestActions) SSH(workingDir string, args ...string) error        { return nil }
func (m *mockGuestActions) Created() bool                                      { return true }
func (m *mockGuestActions) Running(ctx context.Context) bool                   { return true }
func (m *mockGuestActions) Env(string) (string, error)                        { return "", nil }
func (m *mockGuestActions) Set(key, value string) error                        { return nil }
func (m *mockGuestActions) User() (string, error)                              { return "user", nil }
func (m *mockGuestActions) Arch() environment.Arch                             { return "x86_64" }
func (m *mockGuestActions) Read(fileName string) (string, error)               { return "", nil }
func (m *mockGuestActions) Write(fileName string, body []byte) error           { return nil }
func (m *mockGuestActions) Stat(fileName string) (os.FileInfo, error)          { return nil, nil }
func (m *mockGuestActions) RunInteractive(args ...string) error                { return nil }
func (m *mockGuestActions) RunWith(stdin io.Reader, stdout io.Writer, args ...string) error {
	return nil
}
