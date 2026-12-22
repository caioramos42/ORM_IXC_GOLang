package main

import (
	"fmt"
	"github.com/caioramos42/ORM_IXC_GOLang/context/contextModels"
	"github.com/caioramos42/ORM_IXC_GOLang/context/request"
	crud "github.com/caioramos42/ORM_IXC_GOLang/statmants/CRUD"
	"github.com/caioramos42/ORM_IXC_GOLang/statmants/mappers"
	"github.com/caioramos42/ORM_IXC_GOLang/utils"
	"log"
	"os"
	"path/filepath"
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

	rctx, err := contextmodels.NewRadUsuariosContext(manager)
	if err != nil {
		log.Fatal(err)
	}
	clienteCtx, err := contextmodels.NewClienteContext(manager)
	if err != nil {
		log.Fatal(err)
	}

	results3, err := crud.Select((rctx)).
		Where(rctx.IdGrupo.Equals(454)).
		Inner(
			clienteCtx,
			mappers.NewInner(rctx.IdCliente, clienteCtx.Id),
			clienteCtx.Razao.Like("%"),
		).
		Limit(2000).
		Execute()

	if err := exportResults("rad_usuarios", results3); err != nil {
		log.Fatal(err)
	}

	// ctx, err := contextmodels.NewMotivoDeInclusaoContext(manager)
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// results, err := crud.Select(ctx).
	// 	Where(ctx.Id.LastThan(3)).
	// 	Limit(3).
	// 	Execute()

	// if err != nil {
	// 	log.Fatal(err)
	// }
	// if err := exportResults("motivo_de_inclusao", results); err != nil {
	// 	log.Fatal(err)
	// }
	// printableResults, err := ctx.Printable(results)
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// fmt.Printf("SELECT result: %s\n", printableResults)

	// Ints2To2000 := make([]*int, 0, 1999)
	// for i := 2; i <= 2000; i++ {
	// 	value := new(i)
	// 	Ints2To2000 = append(Ints2To2000, value)
	// }

	// //results2, err := crud.Select(rctx).
	// //	Where(rctx.Id.In(Ints2To2000...)).
	// //	Limit(2000).
	// //		Execute()
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// fmt.Print("\n\n\n\n")
	// results3, err := crud.Select((rctx)).
	// 	Where(rctx.IdGrupo.Equals(454)).
	// 	Inner(
	// 		clienteCtx,
	// 		mappers.NewInner(rctx.IdCliente, clienteCtx.Id),
	// 		clienteCtx.Razao.Like("%"),
	// 	).
	// 	Limit(2000).
	// 	Execute()

	// if err != nil {
	// 	log.Fatal(err)
	// }
	// if err := exportResults("rad_usuarios", results3); err != nil {
	// 	log.Fatal(err)
	// }
	// printableResults3, err := rctx.Printable(results3)
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// fmt.Printf("Exemplo Inner: %s\n", printableResults3)
	// ID_GRUPO: 454, ID: 37
	//printableResults3, err := rctx.Printable(results3)
	//fmt.Printf("SELECT result printable3: %s\n", printableResults3)

	//printableResults2, err := rctx.Printable(results2)
	//fmt.Printf("SELECT result: %s\n", printableResults2)
}

func exportResults(name string, value any) error {
	csvData, err := utils.ToCSV(value)
	if err != nil {
		return fmt.Errorf("export %s to CSV: %w", name, err)
	}
	excelData, err := utils.ToExcel(value)
	if err != nil {
		return fmt.Errorf("export %s to Excel: %w", name, err)
	}
	jsonData, err := utils.ToJSON(value)
	if err != nil {
		return fmt.Errorf("export %s to JSON: %w", name, err)
	}

	const exportDirectory = "exports"
	if err := os.MkdirAll(exportDirectory, 0755); err != nil {
		return fmt.Errorf("create export directory: %w", err)
	}
	files := []struct {
		extension string
		data      []byte
	}{
		{extension: ".csv", data: csvData},
		{extension: ".xlsx", data: excelData},
		{extension: ".json", data: jsonData},
	}
	for _, file := range files {
		path := filepath.Join(exportDirectory, name+file.extension)
		if err := os.WriteFile(path, file.data, 0600); err != nil {
			return fmt.Errorf("write export %q: %w", path, err)
		}
	}
	return nil
}
