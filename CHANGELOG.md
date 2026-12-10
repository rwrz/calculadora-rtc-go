# Changelog

Formato: [Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/). Versões: [SemVer](https://semver.org/lang/pt-BR/).

## Não publicado

## [0.1.0] — a publicar depois do "sim" do dono

Espelha o `POST /regime-geral` e a rota 7 dos dados abertos da calculadora oficial do regime regular 1.7.3, base
V0074. Diferencial contra a imagem da tag: 539 casos, 8.478 entradas do corpus (sementes 1–3), 1.911 da matriz de
tpDoc, 2.000 notas do lote de arredondamento e 2.090 pedidos da rota 7, **0 divergências**.

### Adicionado
- `rtc.Padrao().Regular().Calcular(regular.Operacao)`: o cálculo de CBS, IBS e IS do `/regime-geral`, com o ROC
  (`rtc.JSON` dá o corpo igual, byte a byte), os avisos do `x-warning-dados-simulados` e o erro do Java
  (`*erro.Erro`: status, título, slug, `detail`), inclusive a Bean Validation com as mensagens do Hibernate.
- `rtc.Padrao().Consulta().ClassificacaoCbsIbs(cClassTrib, data)`: a rota 7
  (`/dados-abertos/classificacoes-tributarias/cbs-ibs/{c}`), igual ao Java em todo código × 11 datas.
- Leitura do JSON do `/regime-geral` com as coerções do Jackson (texto em branco é nulo, inteiro em texto, número em
  campo de texto, truncamento de fração em inteiro) e o padrão de data do Java.
- `ferramentas/oraculo`: `corpus` (gera entradas cruzando classificação × datas × tipos de documento), `comparar`,
  `selecionar` (guarda as respostas novas como casos) e `rota7`.
- `ferramentas/paridade`: as consultas do cálculo contra a SQL do Java. As ad valorem e ad rem também numa cópia da base com
  exceções e empates sintéticos.
- `ferramentas/lote`: o lote de arredondamento do Java (`GeradorLoteArredondamento`, igual byte a byte) com os
  invariantes I1–I7 (`TestLoteArredondamento`); `oraculo lote` o manda ao Java.
- `porte/testes-java.md`: cada teste Java do regime geral ligado ao caso Go que confere o mesmo comportamento.
- Seção "Paridade com defeitos do Java" no README, com um `TestJava_…` por defeito.

### Corrigido
- `decimal`: o texto de um número no JSON é aparado como no Jackson (`" 100 "`).
- `regular.DataHora`: recusa deslocamento além de ±18:00 ou com minuto acima de 59, como o `ZoneOffset`.
- Inteiro em texto com zero à esquerda (`"007"`, `"03550308"`) é lido como o número, como no Jackson.
- `tpEnteGov` e `tpOperGov` em texto: aparados e comparados com o código (`" 1 "` passa, `"01"` não), como o
  `EnumDeserializer`.
- `"itens":[null]` dá o 500 do Java (NullPointerException depois das validações), defeito 10 da lista do README.

### Das fatias F1 e F2 (também entram na 0.1.0)

- `decimal`: o `BigDecimal` da calculadora oficial (escala, divisão com 34 dígitos, `toString`/`toPlainString`) e a
  política de arredondamento ADR003 (`ValorFiscal`, `AliquotaPublicada`, `Totalizar`, `Ratear`, formatos do JSON e
  da memória de cálculo). Conferido contra o JDK 25 em 2,5 milhões de operações, sem divergência.
- `internal/expressao`: o avaliador das expressões dos tratamentos tributários (gramática fechada da base V0074).
  Conferido contra o avaliador do Java 1.7.3: 21 expressões × 10 mil conjuntos de variáveis, sem divergência.
- Base oficial V0074 embutida (56 tabelas em TSV, conferidas pelo sha256 do `MANIFESTO` na carga) e
  `ferramentas/gerabase`, que a gera dos scripts Flyway da tag com relógio fixo. Igual à base da imagem oficial,
  salvo as 5 células de relógio.
- `rtc.Versao()`, `rtc.JSON()`, `rtc.P()` e `rtc.Padrao()`.
- Caminho do caso T1 (`internal/regular`, ainda não público): corpo JSON igual, byte a byte, ao da calculadora
  oficial 1.7.3.
- `ferramentas/oraculo`: sobe a calculadora oficial num contêiner, captura casos e compara com a biblioteca.
- Automação de versões (desenho §4.6): `ferramentas/difbase` (diferença entre duas bases, tabela a tabela, pela chave),
  `ferramentas/mapaporte` (arquivos Java mudados → arquivos Go que os portam; `-cobertura` faz o relatório do porte) e
  `ferramentas/vigia` com o `vigia.yml` diário: acha versão nova da Receita (tag, `main` ou `release/*`, por commit),
  classifica em só dados ou código e abre o PR de base nova ou a issue de porte. O `diferencial.yml` confere a base e
  os casos contra a imagem do Java em todo PR e toda noite.
