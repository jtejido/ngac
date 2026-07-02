package query

import "github.com/jtejido/ngac/pkg/core/common/prohibition"

type ProhibitionsQuery interface {
	GetProhibitions() ([]prohibition.Prohibition, error)
	GetNodeProhibitions(nodeID int64) ([]prohibition.Prohibition, error)
	GetProcessProhibitions(process string) ([]prohibition.Prohibition, error)
	GetProhibition(name string) (*prohibition.Prohibition, error)
	ProhibitionExists(name string) (bool, error)
	GetInheritedProhibitionsFor(subjectID int64) ([]prohibition.Prohibition, error)
	GetProhibitionsWithContainer(containerID int64) ([]prohibition.Prohibition, error)
}
