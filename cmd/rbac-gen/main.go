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
	pythonOut := flag.String("python", "", "Куда помещать сгенерированные Python файлы (e.g. rbac_py)")
	flag.Parse()

	if *configPath == "" {
		fmt.Println("Как пользоваться: rbac-gen --config configs/rbac.yaml --out internal/rbac --package rbac [--python rbac_py]")
		os.Exit(1)
	}

	cfg, err := loader.Load(*configPath)
	if err != nil {
		panic(err)
	}

	hasAll := false
	for _, rc := range cfg.Roles {
		for _, p := range rc.Permissions {
			if p == "ALL" {
				hasAll = true
				break
			}
		}
		if hasAll {
			break
		}
	}

	if hasAll && !contains(cfg.Permissions, "ALL") {
		cfg.Permissions = append(cfg.Permissions, "ALL")
	}

	sort.Strings(cfg.Permissions)
	roles := make([]string, 0, len(cfg.Roles))
	for r := range cfg.Roles {
		roles = append(roles, r)
	}
	sort.Strings(roles)

	if *outDir != "" && *pkgName != "" {
		if err := generator.GeneratePermissions(*outDir, *pkgName, cfg.Permissions); err != nil {
			panic(err)
		}
		if err := generator.GenerateRoles(*outDir, *pkgName, roles); err != nil {
			panic(err)
		}
		if err := generator.GenerateRBAC(*outDir, *pkgName, cfg); err != nil {
			panic(err)
		}
		fmt.Println("✅ RBAC code generated for Go")
	}

	if *pythonOut != "" {
		if err := generator.GeneratePermissionsPython(*pythonOut, cfg.Permissions); err != nil {
			panic(err)
		}
		if err := generator.GenerateRolesPython(*pythonOut, roles); err != nil {
			panic(err)
		}
		if err := generator.GenerateRBACPython(*pythonOut, cfg); err != nil {
			panic(err)
		}
		fmt.Println("✅ RBAC code generated for Python")
	}
}

func contains(list []string, item string) bool {
	for _, v := range list {
		if v == item {
			return true
		}
	}
	return false
}
