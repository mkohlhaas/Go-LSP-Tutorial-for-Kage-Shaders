package main

import (
	"bytes"
	"go/ast"
	"go/printer"
	"go/token"
)

var knownReturnTypes = map[string]string{
	"vec2": "vec2", "vec3": "vec3", "vec4": "vec4",
	"ivec2": "ivec2", "ivec3": "ivec3", "ivec4": "ivec4",
	"mat2": "mat2", "mat3": "mat3", "mat4": "mat4",
	"float": "float", "int": "int", "bool": "bool",
	"len": "int", "cap": "int", "frontfacing": "bool",
	"length": "float", "distance": "float", "dot": "float",
	"cross": "vec3",
	"imageDstOrigin": "vec2", "imageDstSize": "vec2", "imageDstTextureSize": "vec2",
	"imageSrc0At": "vec4", "imageSrc0UnsafeAt": "vec4",
	"imageSrc0Origin": "vec2", "imageSrc0Size": "vec2", "imageSrc0TextureSize": "vec2",
	"imageSrc1AtFromSrc0Pos": "vec4", "imageSrc1UnsafeAtFromSrc0Pos": "vec4",
	"imageSrc2AtFromSrc0Pos": "vec4", "imageSrc2UnsafeAtFromSrc0Pos": "vec4",
	"imageSrc3AtFromSrc0Pos": "vec4", "imageSrc3UnsafeAtFromSrc0Pos": "vec4",
	"imageSrc1Origin": "vec2", "imageSrc1Size": "vec2", "imageSrc1TextureSize": "vec2",
	"imageSrc2Origin": "vec2", "imageSrc2Size": "vec2", "imageSrc2TextureSize": "vec2",
	"imageSrc3Origin": "vec2", "imageSrc3Size": "vec2", "imageSrc3TextureSize": "vec2",
}

func buildTypeEnv(fset *token.FileSet, file *ast.File, targetFn *ast.FuncDecl) map[string]string {
	env := make(map[string]string)

	formatType := func(expr ast.Expr) string {
		if expr == nil { return "" }
		var buf bytes.Buffer
		_ = printer.Fprint(&buf, fset, expr)
		return buf.String()
	}

	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				vSpec, ok := spec.(*ast.ValueSpec)
				if !ok { continue }
				t := formatType(vSpec.Type)
				for i, ident := range vSpec.Names {
					if t != "" {
						env[ident.Name] = t
					} else if i < len(vSpec.Values) {
						env[ident.Name] = inferExprType(vSpec.Values[i], env)
					}
				}
			}
		case *ast.FuncDecl:
			if d.Type.Results != nil && len(d.Type.Results.List) > 0 {
				env["fn:"+d.Name.Name] = formatType(d.Type.Results.List[0].Type)
			}
		}
	}

	if targetFn == nil { return env }

	if targetFn.Type.Params != nil {
		for _, field := range targetFn.Type.Params.List {
			t := formatType(field.Type)
			for _, ident := range field.Names { env[ident.Name] = t }
		}
	}

	if targetFn.Body != nil {
		ast.Inspect(targetFn.Body, func(n ast.Node) bool {
			switch s := n.(type) {
			case *ast.AssignStmt:
				if s.Tok == token.DEFINE {
					for i, lhs := range s.Lhs {
						ident, ok := lhs.(*ast.Ident)
						if !ok || i >= len(s.Rhs) { continue }
						if inferred := inferExprType(s.Rhs[i], env); inferred != "" {
							env[ident.Name] = inferred
						}
					}
				}
			case *ast.ValueSpec:
				t := formatType(s.Type)
				for i, ident := range s.Names {
					if t != "" {
						env[ident.Name] = t
					} else if i < len(s.Values) {
						env[ident.Name] = inferExprType(s.Values[i], env)
					}
				}
			}
			return true
		})
	}

	return env
}

func inferExprType(expr ast.Expr, env map[string]string) string {
	switch e := expr.(type) {
	case *ast.ParenExpr:
		return inferExprType(e.X, env)
	case *ast.Ident:
		if e.Name == "true" || e.Name == "false" { return "bool" }
		return env[e.Name]
	case *ast.BasicLit:
		switch e.Kind {
		case token.INT: return "int"
		case token.FLOAT: return "float"
		}
	case *ast.UnaryExpr:
		if e.Op == token.NOT { return "bool" }
		return inferExprType(e.X, env)
	case *ast.SelectorExpr:
		baseType := inferExprType(e.X, env)
		swizzleLen := len(e.Sel.Name)
		isIntVec := baseType == "ivec2" || baseType == "ivec3" || baseType == "ivec4"
		if swizzleLen == 1 {
			if isIntVec { return "int" }
			return "float"
		}
		if swizzleLen >= 2 && swizzleLen <= 4 {
			if isIntVec { return "ivec" + string(rune('0'+swizzleLen)) }
			return "vec" + string(rune('0'+swizzleLen))
		}
	case *ast.IndexExpr:
		baseType := inferExprType(e.X, env)
		switch baseType {
		case "vec2", "vec3", "vec4": return "float"
		case "ivec2", "ivec3", "ivec4": return "int"
		case "mat2": return "vec2"
		case "mat3": return "vec3"
		case "mat4": return "vec4"
		}
	case *ast.CallExpr:
		if ident, ok := e.Fun.(*ast.Ident); ok {
			if ret, exists := knownReturnTypes[ident.Name]; exists { return ret }
			if ret, exists := env["fn:"+ident.Name]; exists { return ret }
			if len(e.Args) > 0 { return inferExprType(e.Args[0], env) }
		}
	case *ast.BinaryExpr:
		switch e.Op {
		case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ, token.LAND, token.LOR:
			return "bool"
		}
		leftType := inferExprType(e.X, env)
		rightType := inferExprType(e.Y, env)
		if isCompositeType(leftType) { return leftType }
		if isCompositeType(rightType) { return rightType }
		if leftType == "float" || rightType == "float" { return "float" }
		if leftType != "" { return leftType }
		return rightType
	}
	return ""
}

func isCompositeType(t string) bool {
	switch t {
	case "vec2", "vec3", "vec4", "ivec2", "ivec3", "ivec4", "mat2", "mat3", "mat4":
		return true
	}
	return false
}
