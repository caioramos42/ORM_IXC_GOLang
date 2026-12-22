# ORM IXC Go

ORM em Go para consultar a API de webservice do IXC. O pacote monta buscas, envia requisições `POST` para `/webservice/v1/{tabela}` e converte os registros recebidos em modelos Go.

## Instalação

Adicione o módulo ao seu projeto:

```powershell
go get github.com/caioramos42/ORM_IXC_GOLang@latest
```

Importe os pacotes necessários no código:

```go
import (
	"github.com/caioramos42/ORM_IXC_GOLang/context/contextModels"
	"github.com/caioramos42/ORM_IXC_GOLang/context/request"
	crud "github.com/caioramos42/ORM_IXC_GOLang/statmants/CRUD"
)
```

## Requisitos

- Go na versão declarada em `go.mod` (Go 1.26.1).
- Acesso ao webservice do IXC e um token com permissão de consulta nas tabelas usadas.

## Configuração

Crie um arquivo `.env` na raiz do módulo:

```env
IXC_HOST=ixc.exemplo.com.br
IXC_TOKEN=seu-token
```

O host pode ser informado com ou sem `https://`. O manager acrescenta `/webservice/v1` quando esse caminho ainda não estiver presente. Variáveis já definidas no ambiente têm precedência sobre o arquivo `.env`.

Não versione o `.env` nem compartilhe o token.

## Criar um manager e um contexto

O manager implementa as chamadas HTTP. Cada contexto representa uma tabela e expõe campos tipados para montar filtros:

```go
package main

import (
	"log"
	"os"

	"github.com/caioramos42/ORM_IXC_GOLang/context/contextModels"
	"github.com/caioramos42/ORM_IXC_GOLang/context/request"
	crud "github.com/caioramos42/ORM_IXC_GOLang/statmants/CRUD"
	"github.com/caioramos42/ORM_IXC_GOLang/utils"
)

func main() {
	if err := utils.LoadDotEnv(".env"); err != nil {
		log.Fatal(err)
	}

	manager := request.NewManager(
		os.Getenv("IXC_HOST"),
		os.Getenv("IXC_TOKEN"),
	)

	usuarios, err := contextmodels.NewRadUsuariosContext(manager)
	if err != nil {
		log.Fatal(err)
	}

	resultados, err := crud.Select(usuarios).
		Where(usuarios.IdGrupo.Equals(454)).
		Limit(20).
		Execute()
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("registros encontrados: %d", len(resultados))
}
```

`Execute` retorna `[]T`, onde `T` é o modelo do contexto escolhido.

## Contextos disponíveis

| Construtor | Tabela IXC | Modelo |
| --- | --- | --- |
| `NewAReceberContext` | `fn_areceber` | `ContasAReceberModel` |
| `NewAtendimentoContext` | `su_ticket` | `AtendimentoModel` |
| `NewAssuntoContext` | `su_oss_assunto` | `Assunto` |
| `NewCaixaDeAtendimentoContext` | `rad_caixa_ftth` | `CaixaDeAtendimentoModel` |
| `NewCarteiraDeCobrancaContext` | `fn_carteira_cobranca` | `CarteiraDeCobrancaModel` |
| `NewCidadeContext` | `cidade` | `CidadeModel` |
| `NewClasseFinanceiraAnaliticaContext` | `planejamento_analitico_finan` | `ClasseFinanceiraAnaliticaModel` |
| `NewClienteContext` | `cliente` | `ClienteModel` |
| `NewClienteFibraContext` | `radpop_radio_cliente_fibra` | `ClienteFibraModel` |
| `NewColaboradoresContext` | `funcionarios` | `ColaboradoresModel` |
| `NewContaContabilSinteticaContext` | `planejamento_analitico` | `ContaContabilSinteticaModel` |
| `NewContratoDoClienteContext` | `cliente_contrato` | `ContratoDoClienteModel` |
| `NewGrupoDeUsuariosContext` | `usuarios_grupo` | `GrupoDeUsuariosModel` |
| `NewMotivoDeInclusaoContext` | `cliente_contrato_motivo_inclusao` | `MotivoDeInclusao` |
| `NewMovimentoDeProdutosContext` | `movimento_produtos` | `MovimentoDeProdutosModel` |
| `NewPatrimonioContext` | `patrimonio` | `PatrimonioModel` |
| `NewPlanoDeVendaContext` | `vd_contratos` | `PlanoDeVendaModel` |
| `NewPlanosPorContratoContext` | `vd_contratos_produtos` | `PlanosPorContratoModel` |
| `NewProdutosContext` | `produtos` | `ProdutosModel` |
| `NewRadacctContext` | `radacct` | `RadacctModel` |
| `NewRadUsuariosContext` | `radusuarios` | `RadUsuariosModel` |
| `NewRastreadoresDeVeiculosContext` | `veiculos_tracker` | `RastreadoresDeVeiculosModel` |
| `NewServiceOrderContext` | `su_oss_chamado` | `ServiceOrderModel` |
| `NewSetorContext` | `empresa_setor` | `SetorModel` |
| `NewTipoDeCobrancaDoContratoContext` | `cliente_contrato_tipo` | `TipoDeCobrancaDoContratoModel` |
| `NewTipoDocumentoContext` | `tipo_documento` | `TipoDocumentoModel` |
| `NewTransmissorContext` | `radpop_radio` | `TransmissorModel` |
| `NewUsuariosContext` | `usuarios` | `UsuariosModel` |
| `NewUsuariosSVAContext` | `sva_usuarios` | `UsuariosSVAModel` |
| `NewUsuarioTVContext` | `tv_usuarios` | `UsuarioTVModel` |
| `NewVeiculosContext` | `veiculos` | `VeiculosModel` |
| `NewVendedorContext` | `vendedor` | `VendedorModel` |
| `NewViewVdContratosProdutosGenContext` | `view_vd_contratos_produtos_gen` | `ViewVdContratosProdutosGenModel` |

Os modelos e campos foram espelhados das anotações `Mapped[...]` dos contextos existentes no projeto Python. Valores de enumeração do IXC são representados como strings; campos `Optional[...]` são ponteiros quando o tipo permite ausência. Nos modelos com ponteiros, confira se o valor é `nil` antes de desreferenciá-lo.

## Operadores de campo

Os campos tipados oferecem operadores como `Equals`, `Different`, `Like`, `NotLike`, `In`, `NotIn`, `MoreThan`, `MoreThanEquals`, `LastThan`, `LastThanEqual`, `Between` e `NotBetween`.

```go
// Busca por igualdade
porGrupo := usuarios.IdGrupo.Equals(454)

// Lista de valores: os tipos precisam corresponder ao tipo do campo
ids := usuarios.Id.In(10, 20, 30)

// Comparação de texto
porLogin := usuarios.Login.Like("%exemplo%")

// Intervalo
porFaixa := usuarios.IdGrupo.Between(100, 200)
```

Os métodos de campo produzem condições; passe-as a `Where` para executar a busca:

```go
resultados, err := crud.Select(usuarios).
	Where(usuarios.IdGrupo.Equals(454)).
	Limit(100).
	Page(1).
	OrderBy("id", enums.DESC).
	Execute()
```

`Limit` define o tamanho máximo da página e `Page` escolhe a página. Sem limite explícito, o builder usa `9999` e o manager pagina os resultados até completar a consulta.

## Combinar condições

Passe várias condições a `Where` para combiná-las com `AND`:

```go
resultados, err := crud.Select(usuarios).
	Where(
		usuarios.IdGrupo.Equals(454),
		usuarios.Login.Like("%suporte%"),
	).
	Execute()
```

Para combinar condições com `AND` ou `OR`, use `logicoperators`:

```go
import logicoperators "github.com/caioramos42/ORM_IXC_GOLang/statmants/logicOperators"

condicao := logicoperators.OR(
	usuarios.Id.Equals(new(37)),
	usuarios.IdGrupo.Equals(454),
)

resultados, err := crud.Select(usuarios).Where(condicao).Execute()
```

As condições são enviadas no formato `grid_param` do IXC. `AND` e `OR` definem a ligação das condições adicionadas; não conte com agrupamento arbitrário de expressões aninhadas.

## Relação entre tabelas com `Inner`

`Inner` faz a busca principal, usa os valores do campo de origem para consultar o campo relacionado com `IN`, aplica a condição adicional à tabela de destino e mantém os registros de origem que encontram correspondência.

```go
import "github.com/caioramos42/ORM_IXC_GOLang/statmants/mappers"

usuarios, err := contextmodels.NewRadUsuariosContext(manager)
if err != nil {
	return err
}
clientes, err := contextmodels.NewClienteContext(manager)
if err != nil {
	return err
}

resultado, err := crud.Select(usuarios).
	Where(usuarios.IdGrupo.Equals(454)).
	Inner(
		clientes,
		mappers.NewInner(usuarios.IdCliente, clientes.Id),
		clientes.Razao.Like("%"),
	).
	Execute()
```

O exemplo relaciona `radusuarios.id_cliente` a `cliente.id` e exige que `cliente.razao` corresponda ao filtro. Os dois campos de `NewInner` podem ter tipos Go diferentes, desde que representem valores comparáveis na relação.

O modelo `RadUsuariosModel` preserva os campos relacionados para exportação. CSV e Excel os nomeiam com o prefixo da tabela, por exemplo `cliente.id` e `cliente.razao`.

## Exportar resultados

Os utilitários exportam slices de structs para CSV, XLSX e JSON:

```go
csvData, err := utils.ToCSV(resultado)
if err != nil {
	return err
}

excelData, err := utils.ToExcel(resultado)
if err != nil {
	return err
}

jsonData, err := utils.ToJSON(resultado)
if err != nil {
	return err
}

if err := os.MkdirAll("exports", 0755); err != nil {
	return err
}
if err := os.WriteFile("exports/usuarios.csv", csvData, 0600); err != nil {
	return err
}
if err := os.WriteFile("exports/usuarios.xlsx", excelData, 0600); err != nil {
	return err
}
if err := os.WriteFile("exports/usuarios.json", jsonData, 0600); err != nil {
	return err
}
```

Para imprimir os valores de um modelo sem endereços de ponteiros, use `Printable` do contexto:

```go
texto, err := usuarios.Printable(resultado)
if err != nil {
	return err
}
fmt.Println(texto)
```

## Exemplo incluído

`examples/basic/main.go` carrega `.env`, consulta `radusuarios` do grupo `454`, aplica um `Inner` em `cliente` e grava os resultados em `exports/rad_usuarios.csv`, `exports/rad_usuarios.xlsx` e `exports/rad_usuarios.json`.

Execute com:

```powershell
go run ./examples/basic
```

O manager registra método, URL, cabeçalho `ixcsoft` e corpo da busca para depuração. O token de autorização não é registrado; o corpo pode conter valores dos filtros usados na consulta.

## Testes

```powershell
go test ./...
```
