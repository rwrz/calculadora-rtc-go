# calculadora-rtc-go

Porte em Go das calculadoras oficiais de CBS/IBS da Receita Federal do Brasil
(Reforma Tributária do Consumo — EC 132/2023, LC 214/2025):

- [calculadora-rtc-regime-regular](https://github.com/ReceitaFederal/calculadora-rtc-regime-regular) 1.7.3
- [calculadora-rtc-simples-nacional](https://github.com/ReceitaFederal/calculadora-rtc-simples-nacional) 1.0.2

Biblioteca pura (sem servidor, sem JVM, sem rede, sem relógio), com a base oficial embutida e cada
versão conferida contra o Java oficial.

> **Em desenvolvimento.** A v0.1.0 traz o cálculo do regime regular (`POST /regime-geral`) e a consulta da
> classificação tributária (rota 7 dos dados abertos). O Simples Nacional, o pedágio, o XML e as outras consultas vêm
> nas fatias seguintes. Projeto independente, sem vínculo com a Receita Federal. Os resultados não substituem a
> calculadora oficial nem orientação contábil.

## Uso

```go
import (
	rtc "github.com/rwrz/calculadora-rtc-go"
	"github.com/rwrz/calculadora-rtc-go/decimal"
	"github.com/rwrz/calculadora-rtc-go/regular"
)

dh, _ := regular.NovaDataHora("2026-10-20T10:00:00-03:00")
op := regular.Operacao{
	ID: rtc.P("arred-rg01"), Versao: rtc.P("0.0.1"), DhFatoGerador: &dh,
	Municipio: rtc.P[int64](3550308), UF: rtc.P("SP"), TpDoc: rtc.P[int64](55),
	Itens: []regular.Item{{
		Numero: rtc.P[int64](1), CST: rtc.P("000"), CClassTrib: rtc.P("000001"),
		BaseCalculo: rtc.P(decimal.DeTextoOuPanico("25.0")), NCM: rtc.P("84713012"),
	}},
}
roc, avisos, err := rtc.Padrao().Regular().Calcular(op) // vCBS 0.22, vIBS 0.02, sem avisos
corpo, _ := rtc.JSON(roc)                                // o mesmo JSON, byte a byte, do POST /regime-geral

c, err := rtc.Padrao().Consulta().ClassificacaoCbsIbs("000001", "2026-10-20") // GET /dados-abertos/classificacoes-tributarias/cbs-ibs/{c}
```

- A entrada também pode vir do JSON do `POST /regime-geral` (`json.Unmarshal` em `regular.Operacao`): o padrão de
  data e as coerções do Jackson (texto em branco vira nulo, `"+7"` vira 7, número em campo de texto vira texto) são os
  do Java.
- O erro é um `*erro.Erro` com o que o Java poria no corpo: `Status`, `Titulo`, `Problema` (o slug do `type`),
  `Detalhe` e, na validação, `Campos`. `timestamp` e `instance` são coisa de servidor e ficam de fora.
- Os avisos são o cabeçalho `x-warning-dados-simulados` (`regular.AvisoAliquotasFicticias`, `AvisoCalculosSimulados`).
- `rtc.Versao()` dá a versão da calculadora e da base (`X-CALC-APP-VERSION`, `X-CALC-DB-VERSION`).

## Versões

| biblioteca | RR | base | SN | conferida contra |
|---|---|---|---|---|
| v0.1.0 | 1.7.3 | V0074 | — | imagem da tag 1.7.3 (`Dockerfile.rr`) |

Semver próprio: `v0.N.0` a cada fatia publicada; `v1.0.0` na paridade completa com RR 1.7.3/V0074 e SN 1.0.2.

## Como a paridade com o Java é conferida

| O quê | Como | Resultado hoje |
|---|---|---|
| Números (`decimal`) | `ferramentas/provadecimal`: o mesmo lote de operações no JDK 25 (com o `ArredondamentoUtils` da tag) e no Go | 2,5 milhões de operações, 0 divergências |
| Expressões | `ferramentas/provaexpressao`: o `AvaliadorExpressaoAritmetica` do jar 1.7.3 e o Go, nas 21 expressões da base | 210 mil avaliações, 0 divergências |
| Base | `ferramentas/gerabase` roda os scripts Flyway da tag com relógio fixo; `oraculo base` compara com a base da imagem oficial | 56 tabelas iguais, salvo 5 células de relógio |
| Consultas | `ferramentas/paridade`: cada consulta Go contra a SQL do Java, em todas as chaves × datas de fronteira; as ad valorem e ad rem também numa cópia da base com exceções e empates sintéticos | todas iguais (cálculo, anexos, NCM/NBS, alíquotas) |
| Cálculo, casos | `oraculo rodar`: a calculadora oficial num contêiner (`Dockerfile.rr`) e a biblioteca, mesma entrada; os casos ficam em `testdata` e rodam no `go test` | 539 casos, 539 iguais (com as asserções dos testes Java T1–T5); a ligação de cada teste Java a um caso está em `porte/testes-java.md` |
| Cálculo, corpus | `oraculo corpus -semente N` cruza classificação × datas × tipos de documento e sorteia o resto; `oraculo comparar` | sementes 1–3: 8.478 entradas, 8.478 iguais |
| Cálculo, tpDoc | `testdata/rr-1.7.3/matrizes/tpdoc.jsonl.gz`: entradas dos testes de tpDoc × 21 `tpDoc` × 7 nomenclaturas; `oraculo comparar` | 1.911 pedidos, 1.911 iguais |
| Arredondamento | `ferramentas/lote`: o lote do `GeradorLoteArredondamento` (semente 20261117, byte a byte igual) com os invariantes I1–I7 do Java; `oraculo lote` + `comparar` | 2.000 notas, 0 violações; 2.000 iguais ao Java |
| Rota 7 | `oraculo rota7`: todo código de classificação × 11 datas e entradas | 2.090 pedidos, 2.090 iguais (gravados em `testdata`, conferidos no `go test`; `oraculo rota7 -saida` regrava) |

Comparação: com 200, o corpo byte a byte e os avisos; com erro, status, título, slug do `type` e `detail`; na
validação, o conjunto `[campo: mensagem]`. Em 500 e nos 400 de leitura do Jackson só o status (a mensagem é do
parser).

Os casos ficam em `testdata/rr-1.7.3/casos` (entrada, resposta capturada do Java e as asserções do teste Java); as
entradas de teste da Receita, em `testdata/rr-1.7.3/fixtures` (cópia literal, ver `ORIGEM`).

## Paridade com defeitos do Java

O porte reproduz o Java, inclusive onde ele erra: uma "correção" viraria divergência permanente. A numeração é a
do desenho (§1.13); o teste de cada um tem nome próprio (`TestJava_…`, em `defeitos_test.go`), menos o 9a, que é a
consulta copiada (a paridade das consultas a confere). As linhas "—" são diferenças de leitura que o porte aceita.

| # | O quê | No Go |
|---|---|---|
| 1 | A vigência compara texto, inclusive data com hora: 7 NCM com início `AAAA-MM-DDT00:00:00` só valem do dia seguinte (a 29309051, de 01/02/2026, só a partir de 02/02) | igual (`TestJava_VigenciaComparaTexto`) |
| 2 | O erro "Campos inválidos." (400) sai com o `type` `erro-de-sistema-nao-previsto` | igual (`TestJava_BeanValidationComTipoDeErroDeSistema`) |
| 5 | `possuiPercentualReducao` da rota 7 vem de `SITR_IND_GRED`, não do tratamento | igual (`TestJava_PossuiPercentualReducaoVemDaSituacao`) |
| 8 | Valor que o serializador do ROC recusa (negativo num TDec, `uTrib` com mais de 6 caracteres) lança exceção ao escrever a resposta | igual: `Calcular` devolve 500 (`TestJava_SerializacaoRecusadaDa500`; o negativo é o `decimal.ErrNegativo`) |
| 9a | Filtros de vigência incompletos na consulta da rota 7 | a consulta é copiada como está |
| 9 | Vários itens inválidos: o Java devolve o erro de um deles, ao acaso (`parallelStream`) | **divergência escolhida:** o do menor índice; o diferencial aceita o de qualquer item (`TestJava_VariosItensInvalidosDaOErroDoPrimeiro`) |
| 10 | `"itens":[null]`: o `@Valid` não desce no elemento nulo, e o `getDetalhesImposto` cai num NullPointerException (500), depois de conferidos UF, município e `tpDoc`. No Java o mesmo defeito aparece no Simples | igual (`TestJava_ItemNuloDa500`) |
| 15 | O Jackson diferencia maiúsculas nas chaves; o `encoding/json` não (`"CST"` passa no Go) | **divergência aceita**: só com JSON errado (`TestJava_ChavesSemDiferenciarMaiusculas`) |
| — | Inteiro com mais de 15 dígitos significativos (`"municipio":3550308.99999999999999999`): o Jackson passa por `double` e lê 3550309; o Go trunca o decimal exato e lê 3550308 | **divergência aceita**: só com fração longa num campo inteiro |
| — | Rota 7 com ano negativo (`data=-0001-01-01`): o Java aceita a data e dá 404 REG-005; o Go dá 400 | **divergência aceita**: data fora de qualquer vigência |

Os defeitos das outras consultas e do Simples entram com as fatias que as portam.

## O que fica fora

Servidor HTTP, cabeçalhos como tal, `timestamp`/`instance` dos erros, cache, métricas, OpenAPI e as mensagens do
parser do Jackson: o Go recusa as mesmas entradas com status igual e mensagem própria; as leituras que o diferencial
conferiu (coerção de números e textos, zeros à esquerda, enums em texto, data e hora) estão nos casos `leitura.*`,
`limites.*` e `item-nulo.*`; as duas exceções são as linhas "—" da tabela acima. A lista com o motivo de cada
arquivo Java está em `porte/excluidos.txt`.

## Desenvolvimento

Dois módulos: a biblioteca (raiz, depende só de `github.com/cockroachdb/apd/v3`) e `ferramentas/` (geração, oráculo,
provas; usa SQLite em Go puro e nunca entra no binário de quem usa a biblioteca).

```sh
go test ./...                       # biblioteca
cd ferramentas && go test ./...     # ferramentas

# regerar a base a partir de um clone do regime regular na tag
go run ./gerabase -rr ../../calculadora-rtc-regime-regular -tag 1.7.3 -data 2026-11-26 -db /tmp/base.db
RTC_BASE_DB=/tmp/base.db go test ./paridade/

# oráculo (precisa de Docker)
docker build -f oraculo/Dockerfile.rr -t rfb-calc:1.7.3 ../../calculadora-rtc-regime-regular
go run ./oraculo subir && go run ./oraculo base && go run ./oraculo rodar ../testdata/rr-1.7.3/casos/*.json
go run ./oraculo corpus -semente 1 > /tmp/corpus.jsonl && go run ./oraculo comparar /tmp/corpus.jsonl
go run ./oraculo selecionar -saida ../testdata/rr-1.7.3/casos -prefixo corpus /tmp/corpus.jsonl  # guarda as respostas novas
go run ./oraculo rota7 -saida ../testdata/rr-1.7.3/consultas/rota7.jsonl.gz
go run ./oraculo comparar ../testdata/rr-1.7.3/matrizes/tpdoc.jsonl.gz
go run ./oraculo lote > /tmp/lote.jsonl && go run ./oraculo comparar /tmp/lote.jsonl
```

A regra de import entre pacotes está em `arquitetura_test.go`. Todo arquivo que porta código Java diz de onde veio
na linha `// Origem:`; o que não é portado está em `porte/excluidos.txt`.

## Versão nova da Receita

O GitHub da Receita é um espelho: cada versão chega como um commit `release: … X.Y.Z` numa branch `release/…` e a
tag pode vir dias depois, ou com outro conteúdo. A vigia (`.github/workflows/vigia.yml`, todo dia) compara **commit**,
não número:

- **nada mudou:** termina;
- **só dados** (o diff toca só `flyway/sql`, CHANGELOG, README e o número do `pom.xml`), com tag: gera a base nova,
  roda os testes e o diferencial contra a imagem do Java do commit novo e, tudo verde, abre o PR
  `vigia/rr-<versão>` com a diferença de base no corpo. O merge é do dono;
- **código**, sem tag ou algo vermelho: abre (ou comenta) a issue "RR <versão>: porte" com o mapa do porte (cada
  arquivo Java mudado e os arquivos Go que o citam em `Origem`) e a diferença de base.

```sh
cd ferramentas
go run ./difbase -rr ../../calculadora-rtc-regime-regular -de 1.7.2 -para 1.7.3      # diferença de base, tabela a tabela
go run ./mapaporte -rr ../../calculadora-rtc-regime-regular -de 1.6.1 -para 1.7.3    # Java mudado → Go que o porta
go run ./mapaporte -cobertura -rr ../../calculadora-rtc-regime-regular -sn ../../calculadora-rtc-simples-nacional
go run ./vigia procurar -clone /tmp/receita -saida /tmp/vigia                       # o que a vigia faria hoje
go run ./vigia preparar -clone /tmp/receita -saida /tmp/vigia -seco                  # numa cópia do checkout
```

## Licença

MIT, com o copyright da Receita Federal do Brasil sobre o código e os dados de origem (ver `LICENSE`).
