package main

import (
	"fmt"
	"log"
	"os"

	"orm_ixc_go/context/contextModels"
	"orm_ixc_go/context/request"
	crud "orm_ixc_go/statmants/CRUD"
	"orm_ixc_go/utils"
)

func main() {
	if err := utils.LoadDotEnv(".env"); err != nil {
		log.Fatal(err)
	}

	host := os.Getenv("IXC_HOST")
	token := os.Getenv("IXC_TOKEN")
	if host == "" || token == "" {
		log.Fatal("set IXC_HOST and IXC_TOKEN to run the SELECT example")
	}

	manager := request.NewManager(host, token)
	ctx, err := contextmodels.NewMotivoDeInclusaoContext(manager)
	if err != nil {
		log.Fatal(err)
	}
	rctx, err := contextmodels.NewRadUsuariosContext(manager)
	if err != nil {
		log.Fatal(err)
	}

	results, err := crud.Select(ctx).
		Where(ctx.Id.LastThan(3)).
		Limit(3).
		Execute()

	if err != nil {
		log.Fatal(err)
	}
	printableResults, err := ctx.Printable(results)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("SELECT result: %s\n", printableResults)

	Ints2To2000 := make([]*int, 0, 1999)
	for i := 2; i <= 2000; i++{
		value := new(i)
		*value = i
		Ints2To2000 = append(Ints2To2000, new(i))
	}

	results2, err := crud.Select(rctx).
		Where(rctx.Id.In(Ints2To2000...)).
		Limit(2000).
		Execute()
	if err != nil {
		log.Fatal(err)
	}

	printableResults2, err := rctx.Printable(results2)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("SELECT result: %s\n", printableResults2)
}
