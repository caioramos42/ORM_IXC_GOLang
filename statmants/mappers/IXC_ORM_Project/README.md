# ORM_IXC

Uma ORM leve para facilitar interações com a API IXCSoft.

## Visão geral

`ORM_IXC` oferece uma camada de abstração para consumir os serviços REST da IXCSoft usando objetos Python e modelos de pesquisa.

Os principais recursos incluem:
- gerenciamento de requisições HTTP com autenticação básica
- classes de contexto para entidades comuns (cliente, contrato, atendimento, etc.)
- operações CRUD genéricas e buscas por filtro
- abstracao de operadores como |(ou), &(e), like, in, notin, notlike, between, notBetween
- modelos de busca com parâmetros e ordenação

## Instalação

> Este projeto depende de `requests` e `typing_extensions` para seu funcionamento.

```bash
pip install requests
pip install typing_extensions
pip install .
```

Se preferir instalar localmente no repositório:

```bash
python setup.py install
```
## Instalação
```bash
pip install git+https://github.com/caioramos42/IXC_ORM_Project.git@nova-versao
```
## Uso básico

### Inicializar o manager

```python
from ORM_IXC.context.request.manager import Manager

manager = Manager('Ip_servidor', 'chave_api')
```

### Criar um contexto de serviço

```python
from ORM_IXC.context.contextModels.serviceOrder import ServiceOrder

service_order = ServiceOrder(manager)
```

### Buscar por ID

```python
result = service_order.SearchById(308364)
print(result)
```

### Buscar todos os registros

```python
all_records = service_order.SelectAll()
for item in all_records:
    print(item)
```

### Buscar com filtros

```python
from ORM_IXC.models.searchUtils.searchModel import SearchModule
from ORM_IXC.models.searchUtils.gridParamModel import GridParam
from ORM_IXC.enums.operators import Operators

search = SearchModule(
    searchField='status',
    query='F',
    oper=Operators.EQUALS
)
search.appendGridParams(GridParam('id_cliente', Operators.EQUALS, '32099'))

results = service_order.getByFilter(search)
for item in results:
    print(item)
```

### Buscar com mais de um parâmetro e aplicar paginação

```python
search = SearchModule(
    searchField='status',
    query='F',
    oper=Operators.EQUALS
)
search.appendGridParams(GridParam('id_cliente', Operators.EQUALS, '32099'))
search.appendGridParams(GridParam('tipo', Operators.EQUALS, 'C'))
search.setPage(2)
search.setaAmount(50)

results = service_order.getByFilter(search)
print(f'Total encontrados: {len(results)}')
```

### Consumir resultados com cursor

```python
search = SearchModule(
    searchField='tipo',
    query='C',
    oper=Operators.EQUALS
)
for item in service_order.cursorByFilter(search, page_size=100):
    print(item)
```

### Procurar usando statements + execute (`newLoginTest`)
```python

from dotenv import load_dotenv
from ORM_IXC.context.contextModels.login import Login
from ORM_IXC.models.tableModels.loginModel import LoginModel
from ORM_IXC.statemants.select import select
from ORM_IXC.context.request import Manager
import os

from ORM_IXC.utils.makejson import makeJson

load_dotenv()

host = str(os.getenv("IXC_HOST"))
token = str(os.getenv("IXC_TOKEN"))

manager = Manager(host, token)
login = Login(manager)
query = select(login)\
            .where(LoginModel.id > 0,\
                LoginModel.tipo_conexao_mapa == 'F')\
            .limit(500)\
            .order_by("id")\
            .execute()
print([i.id for i in query])
makeJson("myJson", query)
```

### Procurar usando statements + cursor (`newContasAReceberTest`)
``` python
from dotenv import load_dotenv

from ORM_IXC.models.tableModels.contasAReceber import ContasAReceberModel
from ORM_IXC.models.searchUtils.searchModel import SearchModule
from ORM_IXC.context.contextModels.areceber import AReceber
from ORM_IXC.statemants.select import select
from ORM_IXC.context.request import Manager
import os

from ORM_IXC.utils.makejson import makeJsonStream

load_dotenv()

host = str(os.getenv("IXC_HOST"))
token = str(os.getenv("IXC_TOKEN"))

manager = Manager(host, token)
aReceber = AReceber(manager)
query = select(aReceber)\
                        .where(ContasAReceberModel.id > 0)\
                        .limit(300)\
                        .order_by("id")\
                        .cursor()

makeJsonStream("neymarJr", query)
```


### Procurar usando selectAll() (`newContasAReceberTest`)
``` python

from dotenv import load_dotenv

from ORM_IXC.models.tableModels.clienteModel import ClientModel
from ORM_IXC.context.contextModels.cliente import Cliente
from ORM_IXC.statemants.select import select
from ORM_IXC.context.request import Manager
import os

from ORM_IXC.utils.makejson import makeJsonStream

load_dotenv()

host = str(os.getenv("IXC_HOST"))
token = str(os.getenv("IXC_TOKEN"))

manager = Manager(host, token)
contabilSintetica = Cliente(manager)
query = select(contabilSintetica)\
                        .all()

makeJsonStream("neymarJr", query)


```

### Procurar usando selectAllAssync() (`newContasAReceberTest`)
``` python

from dotenv import load_dotenv

from ORM_IXC.models.tableModels.clienteModel import ClientModel
from ORM_IXC.context.contextModels.cliente import Cliente
from ORM_IXC.statemants.select import select
from ORM_IXC.context.request import Manager
import os

from ORM_IXC.utils.makejson import makeJsonStream

load_dotenv()

host = str(os.getenv("IXC_HOST"))
token = str(os.getenv("IXC_TOKEN"))

manager = Manager(host, token)
contabilSintetica = Cliente(manager)
query = select(contabilSintetica)\
                        .allAssync()

makeJsonStream("neymarJr", query)


```

### Inserir usando statements (`newCreateServiceOrderInsertTest.py`)

```python
from ORM_IXC.statemants.insert import insert
from ORM_IXC.models.tableModels.serviceOrderModel import ServiceOrderModel

response = insert(service_order).values(
    ServiceOrderModel(
        id=None,
        id_assunto=217,
        id_atendente='',
        id_cliente=32099,
        tipo='C',
        id_filial=1,
        origem_endereco='M',
        origem_endereco_estrutura='E',
        prioridade='N',
        melhor_horario_agenda='Q',
        setor=2,
        mensagem='Teste Api',
        status='A',
        status_assinatura='A',
        gera_comissao='S',
        liberado='1',
        impresso='N',
        origem_cadastro='P',
        origem_os_aberta='C',
        valor_unit_comissao='0,00',
        valor_total_comissao='0,00',
    )
).execute()

print(response[0].text)
```

### Atualizar usando statements (`newServiceOrderUpdateTest.py`)

```python
from ORM_IXC.statemants.update import update
from ORM_IXC.models.tableModels.serviceOrderModel import ServiceOrderModel

responses = update(service_order) \
    .where(ServiceOrderModel.id == 308364) \
    .values(ServiceOrderModel(status='F')) \
    .execute()

for resp in responses:
    print(resp.status_code, resp.text)
```

### Excluir usando statements (`newServiceOrderDelete.py`)

```python
from ORM_IXC.statemants.update import delete
from ORM_IXC.models.tableModels.serviceOrderModel import ServiceOrderModel

responses = delete(service_order) \
    .where(ServiceOrderModel.id == 308364) \
    .execute()

for resp in responses:
    print(resp.status_code, resp.text)
```
### Busca ultilizando operador like
```python
from dotenv import load_dotenv
from ORM_IXC.models.tableModels.clienteModel import ClientModel
from ORM_IXC.context.contextModels.cliente import Cliente
from ORM_IXC.statemants.CRUD.select import select
from ORM_IXC.context.request import Manager
import os

from ORM_IXC.utils.makejson import makeJsonStream
load_dotenv()

host = str(os.getenv("IXC_HOST"))
token = str(os.getenv("IXC_TOKEN"))

manager = Manager(host, token)
contabilSintetica = Cliente(manager)
query = select(contabilSintetica)\
                        .where(ClientModel.email.like("mar"))\
                        .limit(300)\
                        .order_by("id")\
                        .cursor()

makeJsonStream("neymarJr", query)

```

### Buscando usando o perador In:

```python
from dotenv import load_dotenv
from ORM_IXC.models.tableModels.clienteModel import ClientModel
from ORM_IXC.context.contextModels.cliente import Cliente
from ORM_IXC.statemants.CRUD.select import select
from ORM_IXC.context.request import Manager
import os

from ORM_IXC.utils.makejson import makeJsonStream
load_dotenv()

host = str(os.getenv("IXC_HOST"))
token = str(os.getenv("IXC_TOKEN"))

manager = Manager(host, token)
contabilSintetica = Cliente(manager)
query = select(contabilSintetica)\
                        .where(ClientModel.id.In(5466, 48549, 151, 795, 155))\
                        .limit(300)\
                        .order_by("id")\
                        .cursor()

makeJsonStream("neymarJr", query)
```

### Busca usando o operador Not In:

```python
import os

from dotenv import load_dotenv

from ORM_IXC.context.contextModels.login import Login
from ORM_IXC.context.request import Manager
from ORM_IXC.models.tableModels.loginModel import LoginModel
from ORM_IXC.statemants.CRUD.select import select
from ORM_IXC.utils.makejson import makeJson

load_dotenv()

host = str(os.getenv("IXC_HOST"))
token = str(os.getenv("IXC_TOKEN"))

print(host + " "  + token)
manager = Manager(host, token)

context = Login(manager)

print(LoginModel.id.NotIn(36,37,40).to_dict())

responses = select(context)\
    .where(LoginModel.id.NotIn(36,37,40))\
    .limit(500)\
    .execute()
    
makeJson("testBetween",responses)
```

### Busca usando o operador And e Or:
```python
from dotenv import load_dotenv
from ORM_IXC.context.contextModels.login import Login
from ORM_IXC.models.tableModels.loginModel import LoginModel
from ORM_IXC.statemants.CRUD.select import select
from ORM_IXC.context.request import Manager
import os

from ORM_IXC.utils.makejson import makeJson

load_dotenv()

host = str(os.getenv("IXC_HOST"))
token = str(os.getenv("IXC_TOKEN"))

manager = Manager(host, token)
login = Login(manager)
query = select(login)\
            .where(
                   (LoginModel.id == 78) &
                   (LoginModel.login == "login1@brasillike.com.br") |
                   (LoginModel.id == 37569) &
                   (LoginModel.login == "login2@brasillike.com.br") |
                   (LoginModel.id == 4078) &
                   (LoginModel.login == "login3@brasillike.com.br")
            )\
            .limit(500)\
            .order_by("id", "desc")\
            .execute()
print([i.id for i in query])
makeJson("neymarJr", query)
```


### Pesquisas relacionadas entre tabelas:

```python
from dotenv import load_dotenv

from ORM_IXC.models.tableModels.contratoDoClienteModel import ContratoDoClienteModel
from ORM_IXC.context.contextModels.contratoDoCliente import ContratoDoCliente
from ORM_IXC.context.contextModels.cliente import Cliente
from ORM_IXC.models.tableModels.clienteModel import ClientModel
from ORM_IXC.context.contextModels.areceber import AReceber
from ORM_IXC.models.tableModels.contasAReceber import ContasAReceberModel
from ORM_IXC.statemants.CRUD.select import select
from ORM_IXC.context.request import Manager
from datetime import datetime, timedelta
import os

from ORM_IXC.utils.makejson import makeJson

load_dotenv()
host = str(os.getenv("IXC_HOST"))
token = str(os.getenv("IXC_TOKEN"))

quantityDays = 3

maturity = datetime.today() - timedelta(days=quantityDays)

manager = Manager(host, token)
contratoClient = ContratoDoCliente(manager)
carteiraCobranca = AReceber(manager)
cliente = Cliente(manager)


# Querys
query = select(contratoClient)\
            .where(ContratoDoClienteModel.contrato == "LIKE SAT BASIC")\
            .limit(500)\
            .order_by("id")\
            .execute()

idsList = [i.id.value for i in query]

query = select(carteiraCobranca)\
            .where(ContasAReceberModel.id_contrato.In(*idsList),
                   ContasAReceberModel.valor_recebido == '0.00',
                   ContasAReceberModel.data_vencimento >= maturity.strftime('%Y-%m-%d') + " 00:00:00",
                   ContasAReceberModel.data_vencimento <= maturity.strftime('%Y-%m-%d') + " 23:59:59"
                   )\
            .limit(300)\
            .order_by("id")\
            .execute()
            
idsList = [i.id_cliente.value for i in query]

query = select(cliente)\
            .where(ClientModel.id.In(*idsList))\
            .limit(500)\
            .order_by("id")\
            .execute()

print([i.razao.value for i in query])

makeJson("file", query)

```

### Pesquisas relacionadas com uma unica query:

```python
load_dotenv()
host = str(os.getenv("IXC_HOST"))
token = str(os.getenv("IXC_TOKEN"))

quantityDays = 3

maturity = datetime.today() - timedelta(days=quantityDays)

manager = Manager(host, token)
contratoClient = ContratoDoCliente(manager)
carteiraCobranca = AReceber(manager)
cliente = Cliente(manager)


query = select(cliente)\
            .where(ClientModel.id.In(
                   select(carteiraCobranca)\
                   .where(ContasAReceberModel.id_contrato.In(
                            select(contratoClient)\
                            .where(ContratoDoClienteModel.contrato == "LIKE SAT BASIC")\
                            .limit(500), ContratoDoClienteModel.id))\
                   .limit(300), ContasAReceberModel.id_cliente))\
            .limit(500)\
            .order_by("id")\
            .execute()

print([i.razao.value for i in query])

makeJson("file", query)

```

### InnerJoin:

```python
manager = Manager(host, token)
serviceOrder = ServiceOrder(manager)
assunto = Assunto(manager)


yesterday = (datetime.now() - timedelta(days=1)).strftime('%Y-%m-%d')
yyesterday = (datetime.now() - timedelta(days=7)).strftime('%Y-%m-%d')

query = select(serviceOrder)\
                        .columns(ServiceOrderModel.data_abertura,
                                 AssuntoModel.assunto)\
                        .where(
                           (ServiceOrderModel.data_abertura >= yyesterday + ' 00:00:00') &
                           (ServiceOrderModel.data_abertura <= yesterday + ' 23:59:59') &
                           ServiceOrderModel.id_assunto.In(1,3,4,5)
                           )\
                        .join(assunto, ServiceOrderModel.id_assunto == AssuntoModel.id)\
                        .limit(3000)\
                        .execute()
```


### Operador Between:

```python
host = str(os.getenv("IXC_HOST"))
token = str(os.getenv("IXC_TOKEN"))

manager = Manager(host, token)
context = Login(manager)

query = (
    select(context)
    .where(LoginModel.id.Between(36, 40))
    .limit(500)
)

print(query.to_dict())

responses = query.execute()
```

### Operador Not Between:

```python
host = str(os.getenv("IXC_HOST"))
token = str(os.getenv("IXC_TOKEN"))

manager = Manager(host, token)
context = Login(manager)

query = (
    select(context)
    .where(LoginModel.id.NotBetween(37, 40))
    .limit(500)
)

responses = query.execute()

print(responses)
```

### Junção de diferentes operadores para pesquisas em diferentes tabelas:
```python
host = str(os.getenv("IXC_HOST"))
token = str(os.getenv("IXC_TOKEN"))   

manager = Manager(host, token)
radacct = Radacct(manager)
contrato = ContratoDoCliente(manager)
login = Login(manager)
atendimento = Atendimento(manager)
cliente = Cliente(manager)

yesterday = (datetime.now() - timedelta(days=1)).strftime('%Y/%m/%d')

query = select(radacct)\
    .columns(RadacctModel.username)\
    .where((RadacctModel.acctstoptime >= yesterday + ' 00:00:00') &
           (RadacctModel.acctstoptime <= yesterday + ' 23:59:59'))\
    .limit(3000)\
    .order_by("username")\
    .execute()

counts = Counter(q.username.value for q in query)

valid_users = [user for user, total in counts.items() if total >= 4]

if valid_users:
    search = (LoginModel.login == valid_users[0])
    for user in valid_users[1:]:
        search |= (LoginModel.login == user)
        
    query2 = select(login)\
                .columns(LoginModel.id, ContratoDoClienteModel.id, ClientModel.id, AtendimentoModel.titulo)\
                .where(search)\
                .join(
                    contrato,
                    LoginModel.id_contrato == ContratoDoClienteModel.id,
                    (ContratoDoClienteModel.status == 'A') & 
                    (ContratoDoClienteModel.contrato.like('%WIRELESS')),
                )\
                .join(
                    atendimento,
                    LoginModel.id == AtendimentoModel.id_login,
                    (AtendimentoModel.titulo == 'DESCONEXÕES RECENTES - VERIFICAR COM O CLIENTE') &
                    (AtendimentoModel.su_status == 'S') |
                    (AtendimentoModel.su_status == 'C')
                )\
                .join(
                    cliente,
                    LoginModel.id_cliente == ClientModel.id
                )\
                .limit(3000)\
                .execute()
    seen = set()

    query2 = [
                row 
                for row in query2 
                if not (row.login.value in seen or seen.add(row.login.value))
            ]
    
    print(len(query2))
    makeJson("logins", query2)
```

### Exemplo de criacao de ordem de serviço para logins com desconexões acima de 4

```python

host = str(os.getenv("IXC_HOST"))
token = str(os.getenv("IXC_TOKEN"))   

manager = Manager(host, token)
radacct = Radacct(manager)
contrato = ContratoDoCliente(manager)
login = Login(manager)
atendimento = Atendimento(manager)
cliente = Cliente(manager)
service_order = ServiceOrder(manager)

yesterday = (datetime.now() - timedelta(days=1)).strftime('%Y-%m-%d')

query = (
    select(count(radacct, RadacctModel.username, "contador"))
    .where(
        (RadacctModel.acctstoptime >= yesterday + " 00:00:00") &
        (RadacctModel.acctstoptime <= yesterday + " 23:59:59")
    )
    .groupby(RadacctModel.username)
    .having(radacct.contador >= 4)
    .order_by("acctsessionid")\
    .limit(3000)
    .execute()
)

if query:
    search = (LoginModel.login == query[0].username)
    for user in query[1:]:
        search |= (LoginModel.login == user.username)
        
    query2 = select(distinct(login, LoginModel.login))\
                .columns(LoginModel.id, LoginModel.login, ContratoDoClienteModel.id, ClientModel.id)\
                .where(search)\
                .join(
                    contrato,
                    LoginModel.id_contrato == ContratoDoClienteModel.id,
                    (ContratoDoClienteModel.status == 'A') & 
                    (ContratoDoClienteModel.contrato.like('%WIRELESS')),
                )\
                .join(
                    atendimento,
                    LoginModel.id == AtendimentoModel.id_login,
                    (AtendimentoModel.titulo == 'DESCONEXÕES RECENTES - VERIFICAR COM O CLIENTE') &
                    ((AtendimentoModel.su_status == 'P') |
                    (AtendimentoModel.su_status == 'EP') |
                    (AtendimentoModel.su_status == 'N')),
                    join_type='left'
                )\
                .join(
                    cliente,
                    LoginModel.id_cliente == ClientModel.id
                )\
                .limit(3000)\
                .execute()

    query2 = [q for q in query2 if len(q._inners) <= 2]
    print(query2[0].output_dict()['cliente_contrato.id'])
    makeJson("logins", query2)

    response = insert(atendimento).values(*[AtendimentoModel(
        id = 0,
        tipo="C",
        titulo="DESCONEXÕES RECENTES - VERIFICAR COM O CLIENTE",
        origem_endereco='L',
        origem_endereco_estrutura = 'L',
        atualizar_cliente = 'N',
        finalizar_atendimento = 'N',
        status = 'T',
        su_status = 'N',
        interacao_pendente = 'N',
        melhor_horario_reserva = 'Q',
        prioridade = 'M',
        id_ticket_setor = 7,
        menssagem = 'Cliente com desconexão com número acima de 4. Favor entrar em contato com o cliente para verificar o ocorrido.',
        id_login = q.output_dict()['login.id'],
        id_cliente = q.output_dict()['cliente.id'],
        id_contrato = q.output_dict()['cliente_contrato.id']
    ) for q in query2]).execute()
    print(r for r in response)
```


## Estrutura principal

- `ORM_IXC/context/request/manager.py`: gerencia chamadas HTTP, cabeçalhos e URL base
- `ORM_IXC/context/defaultActions/defaultActions.py`: implementa ações comuns de busca e envio
- `ORM_IXC/context/*.py`: contextos para entidades específicas da IXCSoft
- `ORM_IXC/models/searchUtils`: modelos para busca com filtros
- `ORM_IXC/models/defaultModel.py`: payload genérico para envio de dados
- `ORM_IXC/interfaces`: contratos de contexto e modelo
- `ORM_IXC/enums`: enums de ações, operadores e ordenação

## Observações

- A autenticação é feita via header `Authorization` com `Basic` encoding
- O `Manager` constrói a URL base para o serviço IXCSoft em `https://{host}/webservice/v1/`
- Os métodos CRUD são expostos pelas classes de contexto e podem ser estendidos conforme necessário

## Contribuição

1. Faça um fork do repositório
2. Crie uma branch para sua feature ou correção
3. Abra um pull request explicando a mudança

## Licença

Este projeto está licenciado sob a licença MIT. Veja o arquivo `LICENSE` para mais detalhes.
