# calculadora-rtc-go

Porte em Go das calculadoras oficiais de CBS/IBS da Receita Federal do Brasil
(Reforma Tributária do Consumo — EC 132/2023, LC 214/2025):

- [calculadora-rtc-regime-regular](https://github.com/ReceitaFederal/calculadora-rtc-regime-regular) 1.7.3
- [calculadora-rtc-simples-nacional](https://github.com/ReceitaFederal/calculadora-rtc-simples-nacional) 1.0.2

Biblioteca pura (sem servidor, sem JVM, sem rede, sem relógio), com a base oficial embutida e cada
versão conferida contra o Java oficial.

> **Em desenvolvimento, sem versão publicada.** O cálculo ainda não é público: hoje a biblioteca entrega os números
> (`decimal`), a base embutida e a versão (`rtc.Versao()`). Projeto independente, sem vínculo com a Receita
> Federal. Os resultados não substituem a calculadora oficial nem orientação contábil.

## Como a paridade com o Java é conferida

| O quê | Como | Resultado hoje |
|---|---|---|
| Números (`decimal`) | `ferramentas/provadecimal`: o mesmo lote de operações no JDK 25 (com o `ArredondamentoUtils` da tag) e no Go | 2,5 milhões de operações, 0 divergências |
| Expressões | `ferramentas/provaexpressao`: o `AvaliadorExpressaoAritmetica` do jar 1.7.3 e o Go, nas 21 expressões da base | 210 mil avaliações, 0 divergências |
| Base | `ferramentas/gerabase` roda os scripts Flyway da tag com relógio fixo; `oraculo base` compara com a base da imagem oficial | 56 tabelas iguais, salvo 5 células de relógio |
| Consultas | `ferramentas/paridade`: cada consulta Go contra a SQL do Java, em todas as chaves × datas de fronteira | 6 mil+ consultas iguais |
| Cálculo | `ferramentas/oraculo rodar`: a calculadora oficial num contêiner (`Dockerfile.rr`) e a biblioteca, mesma entrada | caso T1: 1.318 bytes iguais |

Os casos ficam em `testdata/rr-1.7.3/casos` (entrada, resposta capturada do Java e as asserções do teste Java); as
entradas de teste da Receita, em `testdata/rr-1.7.3/fixtures` (cópia literal, ver `ORIGEM`).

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
