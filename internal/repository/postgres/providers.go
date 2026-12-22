package postgres

import (
	"github.com/google/wire"
)

// Providers — набор конструкторов репозиториев для внедрения зависимостей через google/wire.
var Providers = wire.NewSet(
	NewUserRepository,
	NewProjectRepository,
	NewRepositoryRepository,
	NewBranchRepository,
	NewDecompositionRepository,
	NewTaskRepository,
	NewLabelRepository,
	NewNoteRepository,
	NewChecklistRepository,
	NewReleaseRepository,
	NewFileRepository,
)
