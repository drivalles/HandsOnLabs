package main

import (
	"ld-backend/internal/spec"

	"gorm.io/gen"
)

func main() {
	generateCoreDbQueries()
	generateTenantDbQueries()
}

func generateCoreDbQueries() {
	g := gen.NewGenerator(gen.Config{
		OutPath: "internal/impl/back/db/core/query", // where the generated code will live
		Mode:    gen.WithoutContext | gen.WithDefaultQuery,
	})

	for _, t := range ldspec.DbCoreTables {
		g.ApplyBasic(t)
	}
	g.Execute()
}

func generateTenantDbQueries() {
	g := gen.NewGenerator(gen.Config{
		OutPath: "internal/impl/back/db/tenant/query", // where the generated code will live
		Mode:    gen.WithoutContext | gen.WithDefaultQuery,
	})

	for _, t := range ldspec.DbTenantTables {
		g.ApplyBasic(t)
	}
	g.Execute()
}
