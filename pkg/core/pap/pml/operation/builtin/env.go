package builtin

import (
	"os"

	"github.com/jtejido/ngac/pkg/core/pap/modification"
	coreop "github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

var EnvKeyParam = param.NewFormalParameter("key", typepkg.STRING_TYPE)

type Env struct {
	coreop.Function
}

func NewEnv() *Env {
	op := &Env{Function: coreop.Function{Operation: coreop.NewOperation("env", typepkg.STRING_TYPE, []param.FormalParameter{EnvKeyParam}, nil)}}
	op.WithExecutor(func(_ modification.PolicyMachine, _ policyctx.UserContext, args arg.Args) (any, error) {
		key, err := args.Get(EnvKeyParam)
		if err != nil {
			return nil, err
		}
		return os.Getenv(key.(string)), nil
	})
	return op
}
