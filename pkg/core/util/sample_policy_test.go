package util

import (
	"github.com/jtejido/ngac/pkg/core/pap"
	"github.com/jtejido/ngac/pkg/core/pap/admin"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	pml "github.com/jtejido/ngac/pkg/core/pap/pml"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	jsonser "github.com/jtejido/ngac/pkg/core/pap/serialization/json"
)

func LoadSamplePolicyFromPML(papInstance *pap.PAP) error {
	testPC, err := papInstance.Modify().Graph().CreatePolicyClass("test_pc")
	if err != nil {
		return err
	}
	ua1, err := papInstance.Modify().Graph().CreateUserAttribute("ua1", []int64{testPC})
	if err != nil {
		return err
	}
	if _, err := papInstance.Modify().Graph().CreateUser("u1", []int64{ua1}); err != nil {
		return err
	}
	if err := papInstance.Modify().Graph().Associate(ua1, admin.PMAdminBaseOA.NodeID(), accessright.AccessRightWildcard()); err != nil {
		return err
	}
	_, err = pml.Execute(papInstance, policyctx.UserNodeByName("u1"), samplePolicyPML)
	return err
}

func LoadSamplePolicyFromJSON(papInstance *pap.PAP) error {
	return papInstance.Deserialize(samplePolicyJSON, jsonser.JSONDeserializer{})
}

func LoadSamplePolicyPML() string {
	return samplePolicyPML
}

const samplePolicyPML = `set resource access rights ["read", "write", "delete_project", "delete_readme"]

create pc "RBAC"

    create UA "employee" in ["RBAC"]
    create UA "reader" in ["employee"]
    create UA "writer" in ["reader"]
    create UA "deleter" in ["employee"]

    create OA "project" in ["RBAC"]

    associate "reader" to "project" with ["read"]
    associate "writer" to "project" with ["write"]
    associate "deleter" to "project" with ["write"]

create pc "Location"

    create UA "US user" in ["Location"]
    create UA "EU user" in ["Location"]

    create OA "US project" in ["Location"]
    create OA "EU project" in ["Location"]

    associate "US user" to "US project" with ["*"]
    associate "EU user" to "EU project" with ["*"]

create U "us_reader1" in ["reader", "US user"]
create U "us_writer1" in ["writer", "US user"]

create U "eu_reader1" in ["reader", "EU user"]
create U "eu_writer1" in ["writer", "EU user"]

createProject(projectName="us_project1", locProjectAttr="US project")
createProject(projectName="eu_project1", locProjectAttr="EU project")

routine deleteAllProjects(string locProjectOA) {
    foreach project in get_adjacent_ascendants(node_name=locProjectOA) {
        deleteReadme(projectReadme=project + " README")
        deleteProject(projectName=project)
    }
}

@ReqCap({
    require ["delete_readme"] on [projectReadme]
})
adminop deleteReadme(@Node string projectReadme) {
    delete node projectReadme
}

@ReqCap({
    require ["delete_project"] on [projectName]
})
adminop deleteProject(@Node string projectName) {
    delete node projectName
}

@ReqCap({
    require ["assign_to"] on [locProjectAttr]
})
adminop createProject(string projectName, @Node string locProjectAttr) {
   create oa projectName in ["project", locProjectAttr]
   create o projectName + " README" in [projectName]
}

adminop createProjectAdmin(string projectName) {
    uaName := projectName + " admin"
    create UA uaName in ["writer"]
    associate uaName to projectName with ["*"]

    create conj node prohibition "deny admin delete README"
    deny uaName
    arset ["delete_readme"]
    include [projectName]
}

create obligation "create us project admin"
    when any user
    performs "createProject" on (locProjectAttr) {
      return locProjectAttr == "US project"
    }
    do(ctx) {
        createProjectAdmin(projectName=ctx.args.projectName)
    }

create obligation "create eu project admin"
    when any user
    performs "createProject" on (locProjectAttr) {
        return locProjectAttr == "EU project"
    }
    do(ctx) {
        createProjectAdmin(projectName=ctx.args.projectName)
    }`

const samplePolicyJSON = `{
  "resourceAccessRights": [
    "read",
    "delete_readme",
    "delete_project",
    "write"
  ],
  "graph": {
    "pcs": [
      {"id": 1, "name": "RBAC"},
      {"id": 2, "name": "Location"}
    ],
    "uas": [
      {"id": 3, "name": "US user", "assignments": [2], "associations": [{"target": 13, "arset": ["*"]}]},
      {"id": 4, "name": "reader", "assignments": [7], "associations": [{"target": 11, "arset": ["read"]}]},
      {"id": 5, "name": "EU user", "assignments": [2], "associations": [{"target": 9, "arset": ["*"]}]},
      {"id": 6, "name": "writer", "assignments": [4], "associations": [{"target": 11, "arset": ["write"]}]},
      {"id": 7, "name": "employee", "assignments": [1]},
      {"id": 8, "name": "deleter", "assignments": [7], "associations": [{"target": 11, "arset": ["write"]}]}
    ],
    "oas": [
      {"id": 9, "name": "EU project", "assignments": [2]},
      {"id": 10, "name": "us_project1", "assignments": [13, 11]},
      {"id": 11, "name": "project", "assignments": [1]},
      {"id": 12, "name": "eu_project1", "assignments": [11, 9]},
      {"id": 13, "name": "US project", "assignments": [2]}
    ],
    "users": [
      {"id": 14, "name": "eu_writer1", "assignments": [5, 6]},
      {"id": 15, "name": "us_writer1", "assignments": [3, 6]},
      {"id": 16, "name": "eu_reader1", "assignments": [5, 4]},
      {"id": 17, "name": "us_reader1", "assignments": [3, 4]}
    ],
    "objects": [
      {"id": 18, "name": "eu_project1 README", "assignments": [12]},
      {"id": 19, "name": "us_project1 README", "assignments": [10]}
    ]
  },
  "prohibitions": [],
  "obligations": [
    {"author": 14, "name": "create us project admin", "pml": "create obligation \"create us project admin\"\n    when any user\n    performs \"createProject\" on (locProjectAttr) {\n      return locProjectAttr == \"US project\"\n    }\n    do(ctx) {\n        createProjectAdmin(projectName=ctx.args.projectName)\n    }"},
    {"author": 14, "name": "create eu project admin", "pml": "create obligation \"create eu project admin\"\n    when any user\n    performs \"createProject\" on (locProjectAttr) {\n        return locProjectAttr == \"EU project\"\n    }\n    do(ctx) {\n        createProjectAdmin(projectName=ctx.args.projectName)\n    }"}
  ],
  "operations": {
    "admin": [
      "@ReqCap({\n    require [\"delete_readme\"] on [projectReadme]\n})\nadminop deleteReadme(@Node string projectReadme) {\n    delete node projectReadme\n}",
      "@ReqCap({\n    require [\"delete_project\"] on [projectName]\n})\nadminop deleteProject(@Node string projectName) {\n    delete node projectName\n}",
      "@ReqCap({\n    require [\"assign_to\"] on [locProjectAttr]\n})\nadminop createProject(string projectName, @Node string locProjectAttr) {\n   create oa projectName in [\"project\", locProjectAttr]\n   create o projectName + \" README\" in [projectName]\n}",
      "adminop createProjectAdmin(string projectName) {\n    uaName := projectName + \" admin\"\n    create UA uaName in [\"writer\"]\n    associate uaName to projectName with [\"*\"]\n\n    create conj node prohibition \"deny admin delete README\"\n    deny uaName\n    arset [\"delete_readme\"]\n    include [projectName]\n}"
    ],
    "routines": [
      "routine deleteAllProjects(string locProjectOA) {\n    foreach project in get_adjacent_ascendants(node_name=locProjectOA) {\n        deleteReadme(project + \" README\")\n        deleteProject(project)\n    }\n}"
    ]
  }
}`
