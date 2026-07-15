package k8s

import (
	"context"
	"fmt"
	"os"
)

// NodeInfo 节点巡检信息（与 client-go 解耦的 DTO）
type NodeInfo struct {
	Name               string
	Ready              bool
	CPUPercent         float64
	MemPercent         float64
	DiskPressure       bool
	MemoryPressure     bool
	PIDPressure        bool
	NetworkUnavailable bool
	Unschedulable      bool
}

// PodInfo Pod 巡检信息
type PodInfo struct {
	Name              string
	Namespace         string
	Phase             string
	Restarts          int32
	Ready             bool
	OOMKilled         bool
	ImagePullBackOff  bool
	CrashLoopBackOff  bool
	Evicted           bool
	ContainerNotReady bool
}

// Inspector K8s 只读巡检接口
type Inspector interface {
	TestConnection(ctx context.Context) error
	GetVersion(ctx context.Context) (string, error)
	ListNodes(ctx context.Context) ([]NodeInfo, error)
	ListPods(ctx context.Context, namespace string) ([]PodInfo, error)
}

// StubInspector 无真实集群 / 无效 kubeconfig 时的占位实现（演示与单测）
type StubInspector struct {
	Connected bool
}

func NewStubInspector(connected bool) *StubInspector {
	return &StubInspector{Connected: connected}
}

func (s *StubInspector) TestConnection(ctx context.Context) error {
	if !s.Connected {
		return fmt.Errorf("cluster unreachable (stub mode)")
	}
	return nil
}

func (s *StubInspector) GetVersion(ctx context.Context) (string, error) {
	if !s.Connected {
		return "", fmt.Errorf("cluster unreachable")
	}
	return "v1.28.0-stub", nil
}

func (s *StubInspector) ListNodes(ctx context.Context) ([]NodeInfo, error) {
	if !s.Connected {
		return nil, fmt.Errorf("cluster unreachable")
	}
	return []NodeInfo{
		{Name: "node-1", Ready: true, CPUPercent: 45, MemPercent: 62},
		{Name: "node-2", Ready: true, CPUPercent: 88, MemPercent: 55, DiskPressure: true},
		{Name: "node-3", Ready: false, CPUPercent: 10, MemPercent: 20, Unschedulable: true, NetworkUnavailable: true},
	}, nil
}

func (s *StubInspector) ListPods(ctx context.Context, namespace string) ([]PodInfo, error) {
	if !s.Connected {
		return nil, fmt.Errorf("cluster unreachable")
	}
	return []PodInfo{
		{Name: "nginx-abc", Namespace: "default", Phase: "Running", Restarts: 0, Ready: true},
		{Name: "api-xyz", Namespace: "default", Phase: "Running", Restarts: 5, Ready: true},
		{Name: "job-fail", Namespace: "default", Phase: "Failed", Restarts: 1, Ready: false},
		{Name: "pull-err", Namespace: "kube-system", Phase: "Pending", Restarts: 0, Ready: false, ImagePullBackOff: true, ContainerNotReady: true},
		{Name: "crash-me", Namespace: "default", Phase: "Running", Restarts: 12, Ready: false, CrashLoopBackOff: true, ContainerNotReady: true},
		{Name: "oom-pod", Namespace: "default", Phase: "Running", Restarts: 2, Ready: false, OOMKilled: true, ContainerNotReady: true},
		{Name: "evicted-1", Namespace: "default", Phase: "Failed", Restarts: 0, Ready: false, Evicted: true},
	}, nil
}

// NewInspector 优先使用真实 kubeconfig；无法解析或强制 stub 时回退演示数据。
// 设置环境变量 K8S_FORCE_STUB=1 可强制 stub。
func NewInspector(kubeconfigPath string) Inspector {
	if os.Getenv("K8S_FORCE_STUB") == "1" {
		return NewStubInspector(true)
	}
	client, err := NewClientInspector(kubeconfigPath)
	if err != nil {
		return NewStubInspector(true)
	}
	return client
}
