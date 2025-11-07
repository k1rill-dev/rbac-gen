package main

import (
	"flag"
	"fmt"
	"os"
	"rbac-gen/internal/generator"
	"rbac-gen/internal/loader"
	"sort"
)

func main() {
	configPath := flag.String("config", "", "Путь до rbac.yaml")
	outDir := flag.String("out", "", "Куда помещать файлы (e.g. internal/rbac)")
	pkgName := flag.String("package", "rbac", "Название пакета с сгенерированными файлами")
	flag.Parse()

	if *configPath == "" || *outDir == "" {
		fmt.Println("Как пользоваться: rbac-gen --config configs/rbac.yaml --out internal/rbac --package rbac")
		os.Exit(1)
	}

	cfg, err := loader.Load(*configPath)
	if err != nil {
		panic(err)
	}

	sort.Strings(cfg.Permissions)
	roles := make([]string, 0, len(cfg.Roles))
	for r := range cfg.Roles {
		roles = append(roles, r)
	}
	sort.Strings(roles)

	if err := generator.GeneratePermissions(*outDir, *pkgName, cfg.Permissions); err != nil {
		panic(err)
	}
	if err := generator.GenerateRoles(*outDir, *pkgName, roles); err != nil {
		panic(err)
	}
	if err := generator.GenerateRBAC(*outDir, *pkgName, cfg); err != nil {
		panic(err)
	}

	fmt.Println("✅ RBAC code generated")
}
