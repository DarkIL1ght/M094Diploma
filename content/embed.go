// Package content — файлы из content/, встроенные в бинарник сервера. Учебный seed сюда не входит: его загружает
// в базу `server seed` (docs/seed.md).
package content

import _ "embed"

// ExamConfig — формат КТ (S-08): направления, блоки, баллы, пороги и правила. Разбирает internal/app/kt.
//
//go:embed exam_config.json
var ExamConfig []byte
