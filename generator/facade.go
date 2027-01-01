package generator

import (
	"codeup.aliyun.com/radionxt/Asn1Codec/ast"
	"codeup.aliyun.com/radionxt/Asn1Codec/generator/gogen"
	"codeup.aliyun.com/radionxt/Asn1Codec/generator/ziggen"
)

func GenerateGo(mod *ast.Module) (string, error) {
	return gogen.GenerateGo(mod)
}

func GenerateGoFiles(mod *ast.Module) (map[string]string, error) {
	return gogen.GenerateGoFiles(mod)
}

func GenerateGoFilesWithPkg(mod *ast.Module, pkgOverride string) (map[string]string, error) {
	return gogen.GenerateGoFilesWithPkg(mod, pkgOverride)
}

func GenerateGoFilesWithOptions(mod *ast.Module, opts Options) (map[string]string, error) {
	return gogen.GenerateGoFilesWithOptions(mod, gogen.Options{
		PackageName:      opts.PackageName,
		Encoding:         opts.Encoding,
		AllowUnsupported: opts.AllowUnsupported,
	})
}

func GenerateZigFilesWithOptions(mod *ast.Module, opts Options) (map[string]string, error) {
	return ziggen.GenerateZigFilesWithOptions(mod, ziggen.Options{
		PackageName:      opts.PackageName,
		Encoding:         opts.Encoding,
		AllowUnsupported: opts.AllowUnsupported,
	})
}

func GenerateZigFilesWithOptionsAndCapabilities(mod *ast.Module, opts Options) (map[string]string, map[string][]string, error) {
	return ziggen.GenerateZigFilesWithOptionsAndCapabilities(mod, ziggen.Options{
		PackageName:      opts.PackageName,
		Encoding:         opts.Encoding,
		AllowUnsupported: opts.AllowUnsupported,
	})
}
