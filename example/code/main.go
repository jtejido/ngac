package main

import (
	"errors"
	"fmt"
	"log"

	"github.com/jtejido/ngac/pkg/core/epp"
	coremempap "github.com/jtejido/ngac/pkg/core/impl/memory/pap"
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	"github.com/jtejido/ngac/pkg/core/pap/operation/reqcap"
	pml "github.com/jtejido/ngac/pkg/core/pap/pml"
	papquery "github.com/jtejido/ngac/pkg/core/pap/query"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pdp"
)

func main() {
	pap, err := coremempap.New()
	if err != nil {
		log.Fatalf("new memory PAP: %v", err)
	}

	must(pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write")))

	pc1ID, err := pap.Modify().Graph().CreatePolicyClass("pc1")
	must(err)
	usersID, err := pap.Modify().Graph().CreateUserAttribute("users", []int64{pc1ID})
	must(err)
	adminID, err := pap.Modify().Graph().CreateUserAttribute("admin", []int64{pc1ID})
	must(err)
	adminUserID, err := pap.Modify().Graph().CreateUser("admin_user", []int64{adminID, usersID})
	must(err)
	must(pap.Modify().Graph().Associate(adminID, usersID, accessright.NewAdmin(accessright.AdminGraphAssignmentDescendantCreate)))

	userHomesID, err := pap.Modify().Graph().CreateObjectAttribute("user homes", []int64{pc1ID})
	must(err)
	userInboxesID, err := pap.Modify().Graph().CreateObjectAttribute("user inboxes", []int64{pc1ID})
	must(err)
	must(pap.Modify().Graph().Associate(adminID, userHomesID, accessright.AccessRightWildcard()))
	must(pap.Modify().Graph().Associate(adminID, userInboxesID, accessright.AccessRightWildcard()))

	must(pap.Modify().Prohibitions().CreateNodeProhibition(
		"deny admin on user inboxes",
		adminID,
		accessright.New("read"),
		map[int64]struct{}{userInboxesID: {}},
		map[int64]struct{}{},
		false,
	))

	nameParam := param.NewNodeNameFormalParameter("name").FormalParameter
	readFile := operation.ResourceOperation{
		Operation: operation.NewOperation(
			"read_file",
			typepkg.VOID_TYPE,
			[]param.FormalParameter{nameParam},
			[]reqcap.RequiredCapability{
				reqcap.NewRequiredCapability(reqcap.NewRequiredPrivilegeOnParameter(nameParam, accessright.New("read"))),
			},
		),
	}
	readFile.WithVoidExecutor(func(query papquery.PolicyQuery, userCtx policyctx.UserContext, args arg.Args) error {
		_ = query
		_ = userCtx
		fileName, err := args.Get(nameParam)
		if err != nil {
			return err
		}
		fmt.Printf("read_file(%q)\n", fileName.(string))
		return nil
	})
	must(pap.Modify().Operations().CreateOperation(readFile))

	usernameParam := param.NewFormalParameter("username", typepkg.STRING_TYPE)
	createUserOp := operation.NewAdminOperation(
		"create_new_user",
		typepkg.VOID_TYPE,
		[]param.FormalParameter{usernameParam},
		[]reqcap.RequiredCapability{
			reqcap.NewRequiredCapability(
				reqcap.NewRequiredPrivilegeOnNode("users", accessright.NewAdmin(accessright.AdminGraphAssignmentDescendantCreate)),
			),
		},
	)
	createUserOp.Operation.WithVoidExecutor(func(pap modification.PAP, userCtx policyctx.UserContext, args arg.Args) error {
		_ = userCtx
		username, err := args.Get(usernameParam)
		if err != nil {
			return err
		}
		name := username.(string)

		if _, err := pap.Modify().Graph().CreateUser(name, []int64{usersID}); err != nil {
			return err
		}
		if _, err := pap.Modify().Graph().CreateObjectAttribute(name+" home", []int64{userHomesID}); err != nil {
			return err
		}
		if _, err := pap.Modify().Graph().CreateObjectAttribute(name+" inbox", []int64{userInboxesID}); err != nil {
			return err
		}
		return nil
	})
	must(pap.Modify().Operations().CreateOperation(createUserOp))

	must(addWelcomeObligation(pap, adminUserID))

	engine := pdp.NewPDP(pap)
	processor := epp.NewEPP(engine, pap.PAP)
	processor.SubscribeTo(engine)

	if _, err := engine.AdjudicateOperation(policyctx.UserNodeByID(adminUserID), "read_file", map[string]any{"name": "user homes"}); err != nil {
		log.Fatalf("admin read_file: %v", err)
	}

	if _, err := engine.AdjudicateOperation(policyctx.UserNodeByID(adminUserID), "create_new_user", map[string]any{"username": "testUser"}); err != nil {
		log.Fatalf("admin create_new_user: %v", err)
	}

	printNodeExists(pap, "testUser")
	printNodeExists(pap, "testUser home")
	printNodeExists(pap, "testUser inbox")
	printNodeExists(pap, "welcome testUser")

	privs, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(adminUserID), policyctx.TargetNodeByName("user homes"))
	must(err)
	fmt.Printf("admin_user privileges on \"user homes\": %v\n", sortedAccessRights(privs))

	_, err = engine.AdjudicateOperation(policyctx.UserNodeByName("testUser"), "create_new_user", map[string]any{"username": "testUser2"})
	var unauthorized *pdp.UnauthorizedException
	fmt.Printf("testUser create_new_user unauthorized: %t\n", errors.As(err, &unauthorized))
}

func addWelcomeObligation(pap *coremempap.MemoryPAP, adminUserID int64) error {
	_, err := pml.Execute(pap.PAP, policyctx.UserNodeByID(adminUserID), `
create obligation "o1"
when any user
performs "create_new_user"
do(ctx) {
    objName := "welcome " + ctx.args.username
    inboxName := ctx.args.username + " inbox"
    create o objName in [inboxName]
}
`)
	return err
}

func printNodeExists(pap *coremempap.MemoryPAP, name string) {
	exists, err := pap.Query().Graph().NodeExistsByName(name)
	must(err)
	fmt.Printf("%s exists: %t\n", name, exists)
}

func sortedAccessRights(arset accessright.AccessRightSet) []string {
	out := make([]string, 0, len(arset))
	for ar := range arset {
		out = append(out, ar)
	}
	for i := 0; i < len(out); i++ {
		for j := i + 1; j < len(out); j++ {
			if out[j] < out[i] {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
