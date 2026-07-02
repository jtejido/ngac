package adjudication

import "github.com/jtejido/ngac/pkg/core/common/graph/node"

type ResourceOperationResult struct {
	Result map[string][]*node.Node
}

func NewResourceOperationResult(result map[string][]*node.Node) ResourceOperationResult {
	return ResourceOperationResult{Result: result}
}

func (r *ResourceOperationResult) GetResult() map[string][]*node.Node {
	if r == nil {
		return nil
	}
	return r.Result
}

func (r *ResourceOperationResult) SetResult(result map[string][]*node.Node) {
	if r == nil {
		return
	}
	r.Result = result
}

func (r *ResourceOperationResult) AddResult(argName string, nodes []*node.Node) *ResourceOperationResult {
	if r.Result == nil {
		r.Result = map[string][]*node.Node{}
	}
	r.Result[argName] = nodes
	return r
}
