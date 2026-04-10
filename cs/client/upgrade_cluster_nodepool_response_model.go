package client

import (
	"github.com/rancher/muchang/utils/tea/dara"
)

type UpgradeClusterNodepoolResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpgradeClusterNodepoolResponseBody `json:"body,omitempty" xml:"body,omitempty" type:"Struct"`
}

func (s UpgradeClusterNodepoolResponse) String() string {
	return dara.Prettify(s)
}

func (s UpgradeClusterNodepoolResponse) GoString() string {
	return s.String()
}

func (s *UpgradeClusterNodepoolResponse) Validate() error {
	return dara.Validate(s)
}
