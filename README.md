# NGAC

The core components of the NIST Policy Machine, ported to Go as a reference implementation of the Next Generation Access Control (NGAC) standard.

## Installation

### Install to a Go module
```bash
go get github.com/jtejido/ngac
```

```go
import (
    "github.com/jtejido/ngac/pkg/core/epp"
    memorypap "github.com/jtejido/ngac/pkg/core/impl/memory/pap"
    "github.com/jtejido/ngac/pkg/core/pdp"
)
```

### Run the examples
```bash
go run ./example/code
go run ./example/pml
```

## Package Description

- `common` - Objects common to other packages.
- `pap` - Policy Administration Point. Provides the Policy Machine implementation of the NGAC PAP interfaces for modifying and querying policy.
- `pdp` - Policy Decision Point. Implementation of an administrative PDP that controls access to admin operations on the PAP.
- `epp` - Event Processing Point. The EPP attaches to a PDP to listen to administrative events while exposing an interface for a PEP to send events.
- `impl` - Policy Machine supported implementations of the PAP interfaces. Included are in-memory, GORM-backed SQL, and Neo4j-related components.

The `pap` package allows you to create NGAC policies without access checks on administrative operations. The `pdp` is designed
to wrap the features of the `pap` and perform access checks on administrative operations. The `epp` package provides a means
of subscribing to PDP events and processing obligations defined in the PAP.

## Getting Started

In general, to start using this library:

```go
pap, err := memorypap.New()
if err != nil {
    panic(err)
}

engine := pdp.NewPDP(pap)
processor := epp.NewEPP(engine, pap.PAP)
processor.SubscribeTo(engine)
```

Below are two code snippets to show the basics of creating an NGAC policy with the Go port. The first example
uses the Go API to create and test a policy. The second defines the policy in PML and tests using Go.

### Go

```go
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

	_, err = pml.Execute(pap.PAP, policyctx.UserNodeByID(adminUserID), `
create obligation "o1"
when any user
performs "create_new_user"
do(ctx) {
    objName := "welcome " + ctx.args.username
    inboxName := ctx.args.username + " inbox"
    create o objName in [inboxName]
}
`)
	must(err)

	engine := pdp.NewPDP(pap)
	processor := epp.NewEPP(engine, pap.PAP)
	processor.SubscribeTo(engine)

	_, err = engine.AdjudicateOperation(policyctx.UserNodeByID(adminUserID), "create_new_user", map[string]any{"username": "testUser"})
	must(err)

	printNodeExists(pap, "testUser home")
	printNodeExists(pap, "testUser inbox")
	printNodeExists(pap, "welcome testUser")

	_, err = engine.AdjudicateOperation(policyctx.UserNodeByName("testUser"), "create_new_user", map[string]any{"username": "testUser2"})
	var unauthorized *pdp.UnauthorizedException
	fmt.Printf("testUser create_new_user unauthorized: %t\n", errors.As(err, &unauthorized))
}

func printNodeExists(pap *coremempap.MemoryPAP, name string) {
	exists, err := pap.Query().Graph().NodeExistsByName(name)
	must(err)
	fmt.Printf("%s exists: %t\n", name, exists)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
```

### PML

```go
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

	_, err = engine.ExecutePML(policyctx.UserNodeByName("admin_user"), `create_new_user(username="testUser")`)
	if err != nil {
		log.Fatalf("admin execute PML: %v", err)
	}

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
```

## Operations

Operations are a fundamental part of NGAC and this Go port. There are 5 types of supported operations:

- Admin Operations: Modify the policy.
- Resource Operations: Represents access on a resource (object).
- Query Operations: Query the policy information.
- Routines: A set of operations, with access checks on each statement rather than the routine itself or its args.
- Functions: Reusable utility operations that do not access the policy.

Only `Admin` and `Resource` operations emit events to the EPP. All operations define a set of formal parameters.
`Admin`, `Resource`, and `Query` operations can define required capabilities which are a set of access rights
a user needs on the actual argument in the call to the operation in order to successfully execute the operation.

### Define an operation
Define an admin and resource operation using PML.

```pml
set resource access rights ["read"]

resourceop read_file(@Node("read") string filename) map[string]any {
    return getNode(filename)
}

adminop create_new_user(string username) {
    require ["admin:graph:assignment:descendant:create"] on ["users"]

    create u username in ["users"]
    create oa username + " home" in ["user homes"]
    create oa username + " inbox" in ["user inboxes"]
}
```

### Execute operation
```go
_, err := pml.Execute(pap.PAP, userCtx, input)

// or

_, err := pdpEngine.ExecutePML(userCtx, input)
```

### Obligation example
Now that the operations are persisted in the PIP, they can be executed by the PDP and the resulting events can be processed
by the EPP against any obligations.

```pml
create obligation "o1"
when any user
performs read_file on (filename) {
    return filename == "file1.txt"
}
do(ctx) {
    // do something
}
```

Now when the PDP executes an operation:

```go
_, err := pdpEngine.AdjudicateOperation(userCtx, "read_file", map[string]any{"filename": "file1.txt"})
```

It will emit an event:

```json
{
  "user": "<username>",
  "process": "<process>",
  "opName": "read_file",
  "args": {
    "filename": "file1.txt"
  }
}
```

Which matches the obligation's operation pattern and the EPP will execute the obligation
response.

## Policy Machine Language (PML)

PML is a domain-specific language for defining NGAC access control policies. It provides a declarative syntax that is
easier to use and maintain than building everything through the Go API.

## JSON Serialization

Policies can be exported and imported using the JSON serializer and deserializer included in the port.

```go
serializer := json.NewSerializer()
payload, err := pap.Serialize(serializer)
if err != nil {
    panic(err)
}

newPap, err := memorypap.New()
if err != nil {
    panic(err)
}

deserializer := json.NewDeserializer()
if err := newPap.Deserialize(payload, deserializer); err != nil {
    panic(err)
}
```

## Custom Policy Store Implementations

In-memory, GORM-backed SQL, and Neo4j-related implementations of the PAP and `PolicyStore` interfaces are provided.

To implement a custom policy store:

1. Implement the `PolicyStore` interface.
```go
type CustomPolicyStore struct {
    // implementation details...
}
```

2. Implement required store interfaces.
- `GraphStore`
- `ProhibitionsStore`
- `ObligationsStore`
- `OperationsStore`

3. Create a custom PAP backed by the store.

See the in-memory and GORM-backed implementations under `pkg/core/impl` for examples.

## Licensing

This repository is a modified derivative work and Go port of the NIST `policy-machine-core` project.

- See [LICENSE.md](LICENSE.md)
- See [NOTICE.md](NOTICE.md)
