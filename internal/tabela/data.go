// SPDX-License-Identifier: MIT

// Package tabela tem os tipos das linhas da base oficial: tabelas.gen.go sai do gerabase, a partir do esquema.
package tabela

// Data é uma data de vigência como a base guarda: texto cru ("2026-02-01" ou "2026-02-01T00:00:00"). As
// consultas do Java comparam texto no SQLite, com a data do fato gerador em "AAAA-MM-DD"; o porte compara texto
// também. Por isso um NCM com início "2026-02-01T00:00:00" não vale no próprio dia 01/02/2026.
type Data string

// AteOuIgual é o "coluna <= :data" do SQLite (texto).
func (d Data) AteOuIgual(em Data) bool { return d <= em }

// DesdeOuIgual é o "coluna >= :data" do SQLite (texto).
func (d Data) DesdeOuIgual(em Data) bool { return d >= em }
