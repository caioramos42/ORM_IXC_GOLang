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

	results, err := crud.Select(ctx).
		Where(ctx.Id.In(1,2,3,4,5,6,7,8,9,10)).
		Limit(1).
		Execute()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("SELECT result: %+v\n", results)
}
