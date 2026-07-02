package main

import (
	"errors"
	"fmt"
	"log"

	"github.com/jtejido/ngac/pkg/core/epp"
	coremempap "github.com/jtejido/ngac/pkg/core/impl/memory/pap"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pdp"
	"github.com/jtejido/ngac/pkg/core/pdp/bootstrap"
)

const policy = `
set resource access rights ["read", "write"]

create pc "pc1"
create ua "users" in ["pc1"]
create ua "admin" in ["pc1"]
assign "admin_user" to ["admin", "users"]
associate "admin" to "users" with ["admin:graph:assignment:descendant:create"]

create oa "user homes" in ["pc1"]
create oa "user inboxes" in ["pc1"]
associate "admin" to "user homes" with ["*"]
associate "admin" to "user inboxes" with ["*"]

create conj node prohibition "deny admin on user inboxes"
deny "admin"
arset ["read"]
include ["user inboxes"]

@ReqCap({
    require ["read"] on [name]
})
resourceop read_file(@Node string name) { }

@ReqCap({
    require ["admin:graph:assignment:descendant:create"] on ["users"]
})
adminop create_new_user(string username) {
    create u username in ["users"]
    create oa username + " home" in ["user homes"]
    create oa username + " inbox" in ["user inboxes"]
}

create obligation "o1"
when any user
performs "create_new_user"
do(ctx) {
    objName := "welcome " + ctx.args.username
    inboxName := ctx.args.username + " inbox"
    create o objName in [inboxName]
}
`

func main() {
	pap, err := coremempap.New()
	if err != nil {
		log.Fatalf("new memory PAP: %v", err)
	}

	engine := pdp.NewPDP(pap)
	if err := engine.Bootstrap(bootstrap.NewPMLBootstrapper("admin_user", policy)); err != nil {
		log.Fatalf("bootstrap policy: %v", err)
	}

	processor := epp.NewEPP(engine, pap.PAP)
	processor.SubscribeTo(engine)

	if _, err := engine.ExecutePML(policyctx.UserNodeByName("admin_user"), `create_new_user(username="testUser")`); err != nil {
		log.Fatalf("admin execute PML: %v", err)
	}

	printNodeExists(pap, "testUser")
	printNodeExists(pap, "testUser home")
	printNodeExists(pap, "testUser inbox")
	printNodeExists(pap, "welcome testUser")

	_, err = engine.ExecutePML(policyctx.UserNodeByName("testUser"), `create_new_user(username="testUser2")`)
	var unauthorized *pdp.UnauthorizedException
	fmt.Printf("testUser create_new_user unauthorized: %t\n", errors.As(err, &unauthorized))
}

func printNodeExists(pap *coremempap.MemoryPAP, name string) {
	exists, err := pap.Query().Graph().NodeExistsByName(name)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s exists: %t\n", name, exists)
}
