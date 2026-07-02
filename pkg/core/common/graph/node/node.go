package node

import (
	"fmt"
)

type Node struct {
	ID         int64
	Name       string
	Type       NodeType
	Properties map[string]string
}

func NewNode() *Node {
	return &Node{Properties: map[string]string{}}
}

func NewNodeWithProperties(id int64, name string, nodeType NodeType, properties map[string]string) *Node {
	return &Node{ID: id, Name: name, Type: nodeType, Properties: cloneProperties(properties)}
}

func NewNodeFromNode(n *Node) *Node {
	if n == nil {
		return nil
	}
	return &Node{ID: n.ID, Name: n.Name, Type: n.Type, Properties: cloneProperties(n.Properties)}
}

func NewNodeBasic(id int64, name string, nodeType NodeType) *Node {
	return &Node{ID: id, Name: name, Type: nodeType, Properties: map[string]string{}}
}

func (n *Node) String() string {
	if n == nil {
		return "<nil>"
	}
	return fmt.Sprintf("%s:%d:%s:%v", n.Name, n.ID, n.Type, n.Properties)
}

func (n *Node) GetID() int64 {
	if n == nil {
		return 0
	}
	return n.ID
}

func (n *Node) GetName() string {
	if n == nil {
		return ""
	}
	return n.Name
}

func (n *Node) GetType() NodeType {
	if n == nil {
		return 0
	}
	return n.Type
}

func (n *Node) GetProperties() map[string]string {
	if n == nil {
		return map[string]string{}
	}
	return cloneProperties(n.Properties)
}

func cloneProperties(properties map[string]string) map[string]string {
	if properties == nil {
		return map[string]string{}
	}
	cloned := make(map[string]string, len(properties))
	for k, v := range properties {
		cloned[k] = v
	}
	return cloned
}
