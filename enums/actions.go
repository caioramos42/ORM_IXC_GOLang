package enums

type Actions struct {
	Method string
	Action string
}

var (
	INSERT Actions = Actions{"POST", ""}
	DELETE Actions = Actions{"DELETE", ""}
	EDIT   Actions = Actions{"PUT", ""}
	LIST   Actions = Actions{"POST", "listar"}
)
