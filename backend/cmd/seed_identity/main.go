package main

import (
	"context"
	"encoding/csv"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"sirius-os/backend/internal/config"
	"sirius-os/backend/internal/database"
	"sirius-os/backend/internal/identity"
)

func main() {
	csvFile := flag.String("file", "seeds/member_identity_records.example.csv", "caminho do CSV da base interna de membros")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("erro ao carregar config: %v", err)
	}

	db, err := database.Open(context.Background(), cfg.DB)
	if err != nil {
		log.Fatalf("erro ao conectar banco: %v", err)
	}
	defer db.Close()

	repo := identity.NewRepository(db)

	f, err := os.Open(*csvFile)
	if err != nil {
		log.Fatalf("erro ao abrir csv: %v", err)
	}
	defer f.Close()

	reader := csv.NewReader(f)
	records, err := reader.ReadAll()
	if err != nil {
		log.Fatalf("erro ao ler csv: %v", err)
	}
	if len(records) <= 1 {
		fmt.Println("nenhum registro para importar")
		return
	}

	imported := 0
	for i, row := range records {
		if i == 0 {
			continue
		}
		if len(row) < 3 {
			log.Printf("linha %d ignorada: colunas insuficientes (mínimo: cpf, full_name, birth_date)", i+1)
			continue
		}
		cpf := strings.TrimSpace(row[0])
		fullName := strings.TrimSpace(row[1])
		birth := strings.TrimSpace(row[2])

		if err := identity.ValidateCPF(cpf); err != nil {
			log.Printf("linha %d ignorada: cpf inválido", i+1)
			continue
		}
		normalizedCPF := identity.NormalizeCPF(cpf)
		cpfHash, err := identity.HashCPF(normalizedCPF, cfg.Auth.CPFHashPepper)
		if err != nil {
			log.Printf("linha %d ignorada: erro hash cpf", i+1)
			continue
		}
		formattedCPF := identity.FormatCPF(normalizedCPF)
		normalizedName := identity.NormalizeFullName(fullName)
		birthDate, err := time.Parse("2006-01-02", birth)
		if err != nil {
			log.Printf("linha %d ignorada: data inválida", i+1)
			continue
		}

		if err := repo.UpsertMember(context.Background(), identity.MemberIdentityInput{
			CPF:                formattedCPF,
			CPFNormalized:      normalizedCPF,
			CPFHash:            cpfHash,
			FullName:           fullName,
			FullNameNormalized: normalizedName,
			BirthDate:          birthDate,
		}); err != nil {
			log.Printf("linha %d ignorada: erro no banco: %v", i+1, err)
			continue
		}
		imported++
	}

	fmt.Printf("importação concluída. registros processados: %d\n", imported)
}
