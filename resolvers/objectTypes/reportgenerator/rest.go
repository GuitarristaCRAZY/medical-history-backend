package reportgenerator

import (
	"fmt"
	"strconv"

	"github.com/pjmd89/gogql/lib/gql/definitionError"
	"github.com/pjmd89/gogql/lib/resolvers"
)

// generateReportREST maneja el endpoint REST /generate?model=X&pageSize=100&startPage=1&endPage=5
func (o *generateDoc) generateReportREST(info resolvers.ResolverInfo) (r resolvers.DataReturn, err definitionError.GQLError) {
	modelName := "User"
	var pageSize, startPage, endPage *int64

	if info.RestInfo != nil {
		// Extraer model
		if v := info.RestInfo.GET["model"]; len(v) > 0 && v[0] != "" {
			modelName = v[0]
		}

		// Extraer pageSize
		if v := info.RestInfo.GET["pageSize"]; len(v) > 0 && v[0] != "" {
			if ps, parseErr := strconv.Atoi(v[0]); parseErr == nil && ps > 0 {
				ps64 := int64(ps)
				pageSize = &ps64
			}
		}

		// Extraer startPage
		if v := info.RestInfo.GET["startPage"]; len(v) > 0 && v[0] != "" {
			if sp, parseErr := strconv.Atoi(v[0]); parseErr == nil && sp > 0 {
				sp64 := int64(sp)
				startPage = &sp64
			}
		}

		// Extraer endPage
		if v := info.RestInfo.GET["endPage"]; len(v) > 0 && v[0] != "" {
			if ep, parseErr := strconv.Atoi(v[0]); parseErr == nil && ep > 0 {
				ep64 := int64(ep)
				endPage = &ep64
			}
		}
	}

	// Validar consistencia de paginación
	if (pageSize != nil && (startPage == nil || endPage == nil)) ||
		(pageSize == nil && (startPage != nil || endPage != nil)) {
		return nil, definitionError.NewFatal("pageSize, startPage and endPage must be provided together or not at all", nil)
	}

	if startPage != nil && endPage != nil && *endPage < *startPage {
		return nil, definitionError.NewFatal("endPage must be >= startPage", nil)
	}

	canonical := normalizeModelName(modelName)
	filename := canonical + ".csv"

	if info.RestInfo == nil || info.RestInfo.Writer == nil {
		return nil, definitionError.NewFatal("no writer available", nil)
	}

	// Crear SpillWriter
	sw, swErr := NewSpillWriter()
	if swErr != nil {
		return nil, definitionError.NewFatal(swErr.Error(), nil)
	}
	defer sw.Cleanup() // Siempre limpiar archivo temporal

	// Generar CSV con paginación si se especifica
	if _, genErr := o.GenerateCSVToWriterWithCount(sw, canonical, pageSize, startPage, endPage, info); genErr != nil {
		return nil, definitionError.NewFatal(genErr.Error(), nil)
	}

	w := info.RestInfo.Writer

	// Configurar headers HTTP
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	w.Header().Set("Content-Length", fmt.Sprintf("%d", sw.Size()))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store, max-age=0")
	w.Header().Set("Pragma", "no-cache")

	w.WriteHeader(200)

	// Escribir contenido (desde buffer o archivo temporal)
	if _, writeErr := sw.WriteTo(w); writeErr != nil {
		fmt.Printf("Error writing CSV response: %v\n", writeErr)
	}

	return nil, nil
}
