// SPDX-License-Identifier: MIT
// Gabarito do avaliador de expressões: chama o AvaliadorExpressaoAritmetica do jar oficial com cada expressão e
// variáveis sorteadas (semente fixa), e escreve: expressão \t variáveis (nome=valor;…) \t resultado (toString).
import br.gov.serpro.rtc.domain.service.calculotributo.AvaliadorExpressaoAritmetica;

import java.io.BufferedReader;
import java.io.BufferedWriter;
import java.io.FileReader;
import java.io.OutputStreamWriter;
import java.math.BigDecimal;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.Random;

public class Prova {
    static Random r;

    static BigDecimal valor(String nome) {
        if (nome.equals("pBio") || nome.equals("percentualReducao") || nome.equals("percentualDiferimento")) {
            int casas = 1 + r.nextInt(8);
            return BigDecimal.valueOf(r.nextInt((int) Math.pow(10, Math.min(casas, 9))), casas);
        }
        int digitos = 1 + r.nextInt(r.nextInt(3) == 0 ? 25 : 12);
        StringBuilder b = new StringBuilder();
        for (int i = 0; i < digitos; i++) b.append((char) ('0' + r.nextInt(10)));
        BigDecimal v = new BigDecimal(new java.math.BigInteger(b.toString()), r.nextInt(12));
        return r.nextInt(15) == 0 ? v.negate() : v;
    }

    public static void main(String[] args) throws Exception {
        r = new Random(Long.parseLong(args[1]));
        int n = Integer.parseInt(args[2]);
        List<String> exprs = new ArrayList<>();
        try (var in = new BufferedReader(new FileReader(args[0], StandardCharsets.UTF_8))) {
            for (String l; (l = in.readLine()) != null; ) if (!l.isBlank()) exprs.add(l);
        }
        var av = new AvaliadorExpressaoAritmetica();
        var pc = AvaliadorExpressaoAritmetica.class.getDeclaredMethod("postConstruct");
        pc.setAccessible(true);
        pc.invoke(av);
        var out = new BufferedWriter(new OutputStreamWriter(System.out, StandardCharsets.UTF_8), 1 << 20);
        String[] nomes = {"baseCalculo", "impostoSeletivoCalculado", "baseCalculoInformada", "impostoSeletivoInformado",
                "aliquotaEfetiva", "aliquotaAdRem", "aliquotaAdValorem", "percentualReducao", "pRedutorCompraGov",
                "aliquota", "quantidade", "tributoCalculado", "percentualDiferimento", "aliquotaAdRemPrincipal",
                "aliquotaAdRemSecundaria", "variacaoPontoPercentual", "pBio"};
        for (String e : exprs) {
            for (int i = 0; i < n; i++) {
                Map<String, BigDecimal> vars = new LinkedHashMap<>();
                StringBuilder vs = new StringBuilder();
                for (String nome : nomes) {
                    if (!e.contains(nome)) continue;
                    BigDecimal x = valor(nome);
                    vars.put(nome, x);
                    if (vs.length() > 0) vs.append(';');
                    vs.append(nome).append('=').append(x);
                }
                String res;
                try {
                    res = av.evaluate(e, vars).toString();
                } catch (RuntimeException ex) {
                    res = "ERRO";
                }
                out.write(e + "\t" + vs + "\t" + res + "\n");
            }
        }
        out.flush();
    }
}
