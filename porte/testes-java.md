# Testes do Java (rr 1.7.3) e onde cada um está no Go

Os testes Java do cálculo do regime geral (`POST /calculadora/regime-geral`) e do que ele usa, ligados ao caso ou ao
teste Go que confere o mesmo comportamento, ou ao motivo de ficarem fora. Os casos (`testdata/rr-1.7.3/casos/*.json`)
guardam a entrada e a resposta do Java, e o `go test` da raiz compara o Go com elas (`TestCasosDoJava`); `oraculo
rodar` pede ao Java de novo. Os métodos montados em código no Java viraram casos com o nome do método (`java.*`).

| Teste Java | No Go |
|---|---|
| `arredondamento/Teste_CasosFixosArredondamento` (T1–T5, `issue_total_cbs`) | casos `Teste_CasosFixosArredondamento.*`, com as asserções do Java |
| `arredondamento/Teste_LoteArredondamento` (+ `GeradorLoteArredondamento`, `VerificadorInvariantesArredondamento`) | `ferramentas/lote`: `TestGeradorIgualAoJava` (o lote sai byte a byte igual), `TestLoteArredondamento` (2.000 notas, I1–I7); `oraculo lote` + `comparar`: 2.000/2.000 iguais ao Java |
| `testesunitarios/shared/Teste_ArredondamentoUtils`, `Teste_ArredondamentoUtilsCopiaUnica` | pacote `decimal` (`politica_test.go`, `decimal_test.go`) |
| `testesunitarios/shared/Teste_ArquiteturaArredondamento` | `arquitetura_test.go` (sem `float` fora do `decimal`) e a política de arredondamento num só lugar (`decimal/politica.go`) |
| `calculoscorretos/cbsibs/Teste_000001_1..8`, `Teste_011002_1`, `Teste_200002_1..4`, `Teste_200032_1..4`, `Teste_510002_1`, `Teste_620001_1` | casos `fixture.calculoscorretos.*` (um por arquivo de entrada) |
| `calculoscorretos/cbsibs/Teste_000001_9` (8 métodos, base do IS derivada) | casos `java.Teste_000001_9.<método>` |
| `calculoscorretos/cbsibs/Teste_000001_EquivalenciaAliquotasNominais` | casos `java.Teste_000001_EquivalenciaAliquotasNominais.<método>` |
| `calculoscorretos/comprasgovernamentais/CompraGovControllerTest`, `CompraGovControllerArquivoTest` | casos `fixture.compras-governamentais.entrada` e `fixture.testes.cenario_*` (os 6 entes e os 2 inválidos) |
| `calculoscorretos/comprasgovernamentais/*Observabilidade*`, `CompraGovService*Test` | fora: observabilidade (`/calculadora/observabilidade`) é de outra fatia; o cálculo é o mesmo dos casos acima |
| `calculoscorretos/memoriacalculo/MemoriaCalculoTest` | caso `fixture.memoria-calculo.entrada` |
| `calculoscorretos/regressao/TesteRegressaoVariosItens` | caso `fixture.varios_itens.Teste_Varios_Itens` |
| `calculoscorretos/regressao/TesteRegressaoVariosItensComObservabilidade` | fora: observabilidade |
| `calculoscorretos/totais/Teste_totais_1` | `@Disabled` no Java: com a V0074 dá 404 (510002 sem vigência em 2027). Vários itens com erro não viram caso (defeito 9); `oraculo comparar` com a entrada dá igual |
| `indicadores/Teste_indicador_gRed_1..4` | casos `fixture.indicadores.*` |
| `tpdoc/Teste_tpdoc_1..8`, `Teste_tpdoc_10` (63 métodos montados em código sobre 8 entradas) | casos `fixture.tpdoc.*` (as entradas) e `tpdoc.*` (48, até 3 por forma de resposta) da matriz `testdata/rr-1.7.3/matrizes/tpdoc.jsonl.gz`: as 9 entradas de tpDoc e 4 classificações (200003, 200014, 200038, 200044) × 21 `tpDoc` (ausente, inexistentes, todos os da base) × 7 nomenclaturas (como está, NCM `00`, `00000000`, `0`, NCM válida, NBS, as duas) = 1.911 pedidos, 1.911 iguais (`oraculo comparar`) |
| `tpdoc/Teste_tpdoc_9_RegressaoAnexoVigenciaExcecao` | chama os repositórios: `ferramentas/paridade` (`TestNomenclaturaExisteEAplicavel`, NCM/NBS aplicável com exceção e vigência) |
| `calculadora/TesteCalculadoraNcmZero` | caso `fixture.ncm-zero.base_operacao` e `java.TesteCalculadoraNcmZero.tpDoc<n>-ncm<zeros>` (os 18 `tpDoc` × `00`/`00000000`); o método de observabilidade fica fora |
| `validacoes/negocio/Teste_validacao_1..26`, `_88`, `_99` | casos `fixture.validacoes.*` (os `@Disabled` 5, 9, 14 e 16 rodam como caso, com a resposta capturada) |
| `validacoes/negocio/Teste_validacao_AliquotasNominaisPorAnoFatoGerador` | casos `java.Teste_validacao_AliquotasNominaisPorAnoFatoGerador.<método>` (11) |
| `config/serializer/OffsetDateTimeCustomDeserializerApiIntegrationTest` e os testes do desserializador | `regular/datahora_test.go` e casos `leitura.n2-*` |
| `observabilidade/*`, `validacoes/pedagio/*`, `pedagio/*`, `nfse/*`, `basecalculo/*_Controller`, `xml/*`, `dadosabertos/*` (menos a rota 7) | fora da F3: rotas que entram nas fatias seguintes (desenho §6). A rota 7 está em `consulta_test.go` (2.090 respostas gravadas) |
| `testesunitarios/*`, `api/model/*`, `domain/service/*` (unidade de classes Java) | cobertos pelo comportamento: os casos acima, os testes de unidade dos pacotes `internal/regular`, `regular`, `decimal`, e a paridade das consultas |
