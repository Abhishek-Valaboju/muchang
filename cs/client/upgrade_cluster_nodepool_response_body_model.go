package client

import (
	"github.com/rancher/muchang/utils/tea/dara"
)

type UpgradeClusterNodepoolResponseBody struct {
	ClusterId *string `json:"cluster_id,omitempty" xml:"cluster_id,omitempty"`
	RequestId *string `json:"request_id,omitempty" xml:"request_id,omitempty"`
	TaskId    *string `json:"task_id,omitempty" xml:"task_id,omitempty"`
}

func (s UpgradeClusterNodepoolResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpgradeClusterNodepoolResponseBody) GoString() string {
	return s.String()
}

func (s *UpgradeClusterNodepoolResponseBody) Validate() error {
	return dara.Validate(s)
}
