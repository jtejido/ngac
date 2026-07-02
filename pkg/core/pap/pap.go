package pap

import (
	"github.com/jtejido/ngac/pkg/core/common/exception"
	commonnode "github.com/jtejido/ngac/pkg/core/common/graph/node"
	"github.com/jtejido/ngac/pkg/core/pap/admin"
	"github.com/jtejido/ngac/pkg/core/pap/id"
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	"github.com/jtejido/ngac/pkg/core/pap/query"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pap/serialization"
	"github.com/jtejido/ngac/pkg/core/pap/store"
)

type PAP struct {
	policyStore    store.PolicyStore
	query          query.PolicyQuery
	modify         modification.PolicyModification
	pluginRegistry *PluginRegistry
}

func NewPAP(policyQuery query.PolicyQuery, policyModification modification.PolicyModification) *PAP {
	return &PAP{query: policyQuery, modify: policyModification}
}

func NewPAPWithStore(policyStore store.PolicyStore) (*PAP, error) {
	pluginRegistry := NewPluginRegistry()
	policyQuery := query.NewPolicyQuerier(
		query.NewGraphQuerier(policyStore),
		query.NewProhibitionsQuerier(policyStore),
		query.NewObligationsQuerier(policyStore),
		query.NewOperationsQuerier(policyStore, pluginRegistry),
		query.NewAccessQuerier(policyStore),
	)
	policyModification := modification.NewPolicyModifier(
		modification.NewGraphModifier(policyStore, id.NewRandomIDGenerator()),
		modification.NewProhibitionsModifier(policyStore),
		modification.NewObligationsModifier(policyStore),
		modification.NewOperationsModifier(policyStore, pluginRegistry),
	)
	pluginRegistry.setOperationsQuery(policyQuery.Operations())

	if err := admin.VerifyAdminPolicy(policyStore.Graph()); err != nil {
		return nil, err
	}

	return &PAP{
		policyStore:    policyStore,
		query:          policyQuery,
		modify:         policyModification,
		pluginRegistry: pluginRegistry,
	}, nil
}

func (p *PAP) Query() query.PolicyQuery {
	return p.query
}

func (p *PAP) Modify() modification.PolicyModification {
	return p.modify
}

func (p *PAP) PolicyStore() store.PolicyStore {
	return p.policyStore
}

func (p *PAP) Plugins() *PluginRegistry {
	return p.pluginRegistry
}

func (p *PAP) CorePAP() *PAP {
	return p
}

func (p *PAP) WithIDGenerator(idGenerator id.IDGenerator) *PAP {
	if setter, ok := p.modify.(*modification.PolicyModifier); ok {
		setter.SetIDGenerator(idGenerator)
	}
	return p
}

func (p *PAP) BeginTx() error {
	if p.policyStore == nil {
		return nil
	}
	return p.policyStore.BeginTx()
}

func (p *PAP) Commit() error {
	if p.policyStore == nil {
		return nil
	}
	return p.policyStore.Commit()
}

func (p *PAP) Rollback() error {
	if p.policyStore == nil {
		return nil
	}
	return p.policyStore.Rollback()
}

func (p *PAP) Reset() error {
	if p.policyStore == nil {
		return nil
	}
	if err := p.policyStore.Reset(); err != nil {
		return err
	}
	return admin.VerifyAdminPolicy(p.policyStore.Graph())
}

func (p *PAP) RunTx(runner func(*PAP) error) error {
	if err := p.BeginTx(); err != nil {
		return err
	}
	if err := runner(p); err != nil {
		_ = p.Rollback()
		return err
	}
	return p.Commit()
}

func (p *PAP) Bootstrap(bootstrapper interface {
	Bootstrap(modification.PolicyMachine) error
}) error {
	exists, err := p.policyExists()
	if err != nil {
		return err
	}
	if exists {
		return exception.NewBootstrapExistingPolicyException()
	}
	return bootstrapper.Bootstrap(p)
}

func (p *PAP) Serialize(serializer serialization.PolicySerializer) (string, error) {
	return serializer.Serialize(p.Query())
}

func (p *PAP) Deserialize(input string, deserializer serialization.PolicyDeserializer) error {
	return deserializer.Deserialize(p, input)
}

func (p *PAP) ExecuteOperation(op operation.Op, userCtx policyctx.UserContext, args arg.Args) (any, error) {
	if err := op.CanExecute(p, userCtx, args); err != nil {
		return nil, err
	}
	return op.Execute(p, userCtx, args)
}

func (p *PAP) policyExists() (bool, error) {
	nodes, err := p.Query().Graph().Search(commonnode.ANY, map[string]string{})
	if err != nil {
		return false, err
	}
	for _, node := range nodes {
		if !admin.IsAdminPolicyNode(node.GetID()) {
			return true, nil
		}
	}

	prohibitions, err := p.Query().Prohibitions().GetProhibitions()
	if err != nil {
		return false, err
	}
	if len(prohibitions) > 0 {
		return true, nil
	}

	obligations, err := p.Query().Obligations().GetObligations()
	if err != nil {
		return false, err
	}
	if len(obligations) > 0 {
		return true, nil
	}

	resourceAccessRights, err := p.PolicyStore().Operations().GetResourceAccessRights()
	if err != nil {
		return false, err
	}
	if len(resourceAccessRights) > 0 {
		return true, nil
	}

	operationNames, err := p.PolicyStore().Operations().GetOperationNames()
	if err != nil {
		return false, err
	}
	return len(operationNames) > 0, nil
}
