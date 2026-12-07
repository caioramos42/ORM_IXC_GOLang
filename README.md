# ORM IXC Go

ORM em Go para consultas à API webservice do IXC.

## Requisitos

- Go 1.26.1 ou compatível com a versão declarada em `go.mod`.
- Acesso à API IXC e um token válido.

## Configuração

Crie um arquivo `.env` na raiz do projeto:

```env
IXC_HOST=seu-host-ixc
IXC_TOKEN=seu-token
```

Não versione o `.env` nem compartilhe o token. O carregador preserva variáveis que já estejam definidas no ambiente. O `Manager` adiciona `https://` e `/webservice/v1` quando não forem informados no host.

## Executar o exemplo

O exemplo de `main.go` carrega o `.env` e faz um SELECT na tabela de motivos de inclusão:

```powershell
go run .
```

## SELECT

Os contextos recebem o manager no construtor e expõem os campos tipados usados nas condições. Exemplo com `radusuarios`:

```go
manager := request.NewManager(os.Getenv("IXC_HOST"), os.Getenv("IXC_TOKEN"))

ctx, err := contextmodels.NewRadUsuariosContext(manager)
if err != nil {
    return err
}

usuarios, err := crud.Select(ctx).
    Where(ctx.Login.Equals("usuario.exemplo")).
    Limit(10).
    Execute()
if err != nil {
    return err
}
```

Também estão disponíveis:

| Contexto | Tabela IXC | Modelo de resposta |
| --- | --- | --- |
| `NewRadUsuariosContext` | `radusuarios` | `RadUsuariosModel` |
| `NewClienteFibraContext` | `radpop_radio_cliente_fibra` | `ClienteFibraModel` |
| `NewMotivoDeInclusaoContext` | `cliente_contrato_motivo_inclusao` | `MotivoDeInclusao` |

Os modelos de `radusuarios` e de fibra seguem os campos do projeto legado. Campos opcionais são representados por ponteiros; valores numéricos opcionais vazios recebidos do IXC são decodificados como `nil`. Os códigos de enumeração do IXC são mantidos como strings.

O builder de SELECT oferece `Where`, `Limit`, `Page`, `OrderBy` e `Execute`. Os campos tipados oferecem operadores como `Equals`, `Like`, `In`, `MoreThan`, `LastThan` e `Between`.

Os contextos implementam `IContextModel.Printable(valor)`, que delega a serialização ao decorator e retorna JSON com os valores apontados em vez dos endereços de memória. Por exemplo, use `ctx.Printable(resultados)` para imprimir os registros de uma consulta.

## Manager e logs

O manager envia as consultas como POST para `/webservice/v1/{tabela}`. Para depuração, registra método, URL, cabeçalhos relevantes e corpo da requisição; o cabeçalho `Authorization` não é registrado. O corpo pode conter os valores dos filtros usados na consulta.

## Testes

Execute a suíte do projeto com:

```powershell
go test ./...
```
