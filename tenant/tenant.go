package tenant

type Org struct {
	ID   string
	Name string
}

var Orgs = map[string]Org{
	"demo-org": {
		ID:   "demo-org",
		Name: "Demo Organization",
	},
}
