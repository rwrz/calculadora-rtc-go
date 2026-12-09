# Changelog

Formato: [Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/). Versões: [SemVer](https://semver.org/lang/pt-BR/).

## Não publicado

### Adicionado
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
