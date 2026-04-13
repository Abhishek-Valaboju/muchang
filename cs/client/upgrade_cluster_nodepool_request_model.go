package client

import (
	"github.com/rancher/muchang/utils/tea/dara"
)

type UpgradeClusterNodepoolRequest struct {
	ImageId           *string                        `json:"image_id,omitempty" xml:"image_id,omitempty"`
	UseReplace        *bool                          `json:"use_replace,omitempty" xml:"use_replace,omitempty"`
	RollingPolicy     *NodepoolUpgradeRollingPolicy   `json:"rolling_policy,omitempty" xml:"rolling_policy,omitempty" type:"Struct"`
	NodeNames         []*string                      `json:"node_names,omitempty" xml:"node_names,omitempty" type:"Repeated"`
	KubernetesVersion  *string                       `json:"kubernetes_version,omitempty" xml:"kubernetes_version,omitempty"`
	RuntimeVersion    *string                        `json:"runtime_version,omitempty" xml:"runtime_version,omitempty"`
	RuntimeType       *string                        `json:"runtime_type,omitempty" xml:"runtime_type,omitempty"`
}

func (s UpgradeClusterNodepoolRequest) String() string {
	return dara.Prettify(s)
}

func (s UpgradeClusterNodepoolRequest) GoString() string {
	return s.String()
}

func (s *UpgradeClusterNodepoolRequest) Validate() error {
	return dara.Validate(s)
}

type NodepoolUpgradeRollingPolicy struct {
	PausePolicy     *string `json:"pause_policy,omitempty" xml:"pause_policy,omitempty"`
	MaxParallelism  *int32  `json:"max_parallelism,omitempty" xml:"max_parallelism,omitempty"`
	BatchInterval   *int32  `json:"batch_interval,omitempty" xml:"batch_interval,omitempty"`
}

func (s NodepoolUpgradeRollingPolicy) String() string {
	return dara.Prettify(s)
}

func (s NodepoolUpgradeRollingPolicy) GoString() string {
	return s.String()
}

func (s *NodepoolUpgradeRollingPolicy) Validate() error {
	return dara.Validate(s)
}
