// SPDX-License-Identifier: MIT
// Gabarito da prova do pacote decimal: sorteia operações (semente fixa) e escreve o resultado do BigDecimal e do
// ArredondamentoUtils da Receita, uma por linha: op \t a \t b \t resultado. Roda no JDK do contêiner oficial
// (eclipse-temurin:25). Compilado junto com shared/util/ArredondamentoUtils.java da tag.
import br.gov.serpro.rtc.shared.util.ArredondamentoUtils;

import java.io.BufferedWriter;
import java.io.OutputStreamWriter;
import java.math.BigDecimal;
import java.math.RoundingMode;
import java.nio.charset.StandardCharsets;
import java.text.DecimalFormat;
import java.text.DecimalFormatSymbols;
import java.util.ArrayList;
import java.util.List;
import java.util.Locale;
import java.util.Random;

public class Gerador {
    static Random r;

    static String numero() {
        int tipo = r.nextInt(10);
        StringBuilder b = new StringBuilder();
        if (r.nextInt(5) == 0) b.append('-');
        int digitos = switch (tipo) {
            case 0 -> 1;
            case 1, 2, 3 -> 1 + r.nextInt(6);
            case 4, 5, 6 -> 1 + r.nextInt(16);
            case 7 -> 1 + r.nextInt(40);
            default -> 1 + r.nextInt(28);
        };
        if (r.nextInt(12) == 0) { b.append('0'); digitos = 1; }
        else for (int i = 0; i < digitos; i++) b.append((char) ('0' + (i == 0 ? 1 + r.nextInt(9) : r.nextInt(10))));
        if (r.nextInt(8) == 0) for (int i = 0; i < r.nextInt(4); i++) b.append('0');
        String s = b.toString();
        int escala = switch (r.nextInt(6)) {
            case 0 -> 0;
            case 1 -> 2;
            case 2 -> 4;
            case 3 -> r.nextInt(12);
            case 4 -> r.nextInt(30) - 5;
            default -> r.nextInt(8);
        };
        return new BigDecimal(new BigDecimal(s).unscaledValue(), escala).toString();
    }

    static String naoNeg() {
        String s = numero();
        return s.startsWith("-") ? s.substring(1) : s;
    }

    static String ptbr(BigDecimal v, String padrao) {
        DecimalFormat f = new DecimalFormat(padrao, DecimalFormatSymbols.getInstance(Locale.forLanguageTag("pt-BR")));
        f.setRoundingMode(RoundingMode.HALF_EVEN);
        return f.format(v);
    }

    static String literal() {
        int casas = r.nextInt(6);
        int inteiros = r.nextInt(5);
        StringBuilder b = new StringBuilder();
        b.append(inteiros == 0 ? "0" : String.valueOf(1 + r.nextInt((int) Math.pow(10, inteiros) - 1)));
        b.append('.');
        for (int i = 0; i < Math.max(1, casas); i++) b.append((char) ('0' + r.nextInt(10)));
        return b.toString();
    }

    public static void main(String[] args) throws Exception {
        long semente = Long.parseLong(args[0]);
        int n = Integer.parseInt(args[1]);
        r = new Random(semente);
        var out = new BufferedWriter(new OutputStreamWriter(System.out, StandardCharsets.UTF_8), 1 << 20);
        String[] ops = {"add", "sub", "mul", "div", "vf", "ap", "al", "down", "strip", "mpl", "mpr", "ts", "plain",
                "fmoeda", "faliq", "fquant", "ptbr2", "ptbr4", "jexl", "ratear", "cmp", "prec"};
        for (int i = 0; i < n; i++) {
            String op = ops[r.nextInt(ops.length)];
            String a = numero(), b = numero(), res;
            BigDecimal A = new BigDecimal(a), B = new BigDecimal(b);
            try {
                res = switch (op) {
                    case "add" -> A.add(B).toString();
                    case "sub" -> ArredondamentoUtils.subtrair(A, B).toString();
                    case "mul" -> ArredondamentoUtils.multiplicar(A, B).toString();
                    case "div" -> ArredondamentoUtils.dividir(A, B).toString();
                    case "vf" -> ArredondamentoUtils.arredondarValorFiscal(A).toString();
                    case "ap" -> ArredondamentoUtils.arredondarAliquotaPublicada(A).toString();
                    case "al" -> { b = String.valueOf(r.nextInt(7)); yield ArredondamentoUtils.arredondarAliquota(A, Integer.valueOf(b)).toString(); }
                    case "down" -> { b = String.valueOf(r.nextInt(7)); yield A.setScale(Integer.parseInt(b), RoundingMode.DOWN).toString(); }
                    case "strip" -> A.stripTrailingZeros().toString();
                    case "mpl" -> { b = String.valueOf(r.nextInt(5)); yield A.movePointLeft(Integer.parseInt(b)).toString(); }
                    case "mpr" -> { b = String.valueOf(r.nextInt(5)); yield A.movePointRight(Integer.parseInt(b)).toString(); }
                    case "ts" -> A.toString();
                    case "plain" -> A.toPlainString();
                    case "fmoeda" -> { a = naoNeg(); yield ArredondamentoUtils.formatarMoeda(new BigDecimal(a)); }
                    case "faliq" -> { a = naoNeg(); yield ArredondamentoUtils.formatarAliquota(new BigDecimal(a)); }
                    case "fquant" -> { a = naoNeg(); yield ArredondamentoUtils.formatarQuantidade(new BigDecimal(a)); }
                    case "ptbr2" -> ptbr(A, "#,##0.00");
                    case "ptbr4" -> ptbr(A, "#,##0.00##");
                    case "jexl" -> { a = literal(); yield new BigDecimal(Double.valueOf(a).toString()).toString(); }
                    case "ratear" -> {
                        List<BigDecimal> xs = new ArrayList<>();
                        StringBuilder sb = new StringBuilder();
                        int k = 1 + r.nextInt(6);
                        for (int j = 0; j < k; j++) {
                            BigDecimal x = new BigDecimal(naoNeg());
                            xs.add(x);
                            if (j > 0) sb.append(' ');
                            sb.append(x);
                        }
                        a = sb.toString();
                        StringBuilder rs = new StringBuilder();
                        for (BigDecimal p : ArredondamentoUtils.ratearValorFiscal(xs)) {
                            if (rs.length() > 0) rs.append(' ');
                            rs.append(p);
                        }
                        yield rs.toString();
                    }
                    case "cmp" -> String.valueOf(A.compareTo(B));
                    case "prec" -> String.valueOf(A.precision());
                    default -> throw new IllegalStateException(op);
                };
            } catch (ArithmeticException e) {
                res = "ERRO";
            }
            out.write(op + "\t" + a + "\t" + b + "\t" + res + "\n");
        }
        out.flush();
    }
}
