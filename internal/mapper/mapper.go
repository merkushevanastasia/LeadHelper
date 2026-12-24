// Package mapper содержит мапперы между слоями приложения: entity
// преобразуются в request/response-представления (dto) и обратно.
package mapper

import (
	"leadhelper/internal/model/dto"
	"leadhelper/internal/model/entity"
)

func ToUserResponse(u entity.User) dto.UserResponse {
	return dto.UserResponse{ID: u.ID, Login: u.Login, Name: u.Name}
}

func ToProjectResponse(p entity.Project) dto.ProjectResponse {
	return dto.ProjectResponse{ID: p.ID, Name: p.Name, Description: p.Description, JiraProjectKey: p.JiraProjectKey, CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt}
}

func ToRepositoryResponse(r entity.Repository) dto.RepositoryResponse {
	return dto.RepositoryResponse{ID: r.ID, ProjectIDs: r.ProjectIDs, Name: r.Name, Description: r.Description, Link: r.Link, CreatedAt: r.CreatedAt}
}

func ToBranchResponse(b entity.Branch) dto.BranchResponse {
	return dto.BranchResponse{ID: b.ID, RepositoryID: b.RepositoryID, Name: b.Name, Purpose: b.Purpose, Link: b.Link, CreatedAt: b.CreatedAt}
}

// ToLabelResponse преобразует доменную метку в representation.
func ToLabelResponse(l entity.Label) dto.LabelResponse {
	return dto.LabelResponse{ID: l.ID, ProjectID: l.ProjectID, Name: l.Name, Description: l.Description, CreatedAt: l.CreatedAt}
}

func ToDecompositionResponse(d entity.Decomposition) dto.DecompositionResponse {
	return dto.DecompositionResponse{ID: d.ID, ProjectID: d.ProjectID, Title: d.Title, Description: d.Description, CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt}
}

func ToTaskResponse(t entity.Task) dto.TaskResponse {
	resp := dto.TaskResponse{
		ID: t.ID, DecompositionID: t.DecompositionID, ProjectID: t.ProjectID, BranchID: t.BranchID,
		RepositoryIDs: t.RepositoryIDs, LabelIDs: t.LabelIDs,
		Title: t.Title, TaskType: string(t.TaskType), Description: t.Description, Scope: t.Scope, DOD: t.DOD,
		WorkArea:     t.WorkArea,
		EstimateWork: t.EstimateWork, EstimateReview: t.EstimateReview, EstimateTotal: t.EstimateTotal(),
		StartDate: t.StartDate, EndDate: t.EndDate, Checklist: t.Checklist, ExternalJiraKey: t.ExternalJiraKey,
		ExternalLinkType: t.ExternalLinkType, Info: t.Info, ExtraInfo: t.ExtraInfo,
		ExtraScope: t.ExtraScope, ExtraDod: t.ExtraDod,
	}
	resp.Refs = make([]dto.TaskRefResponse, 0, len(t.Refs))
	for _, r := range t.Refs {
		resp.Refs = append(resp.Refs, dto.TaskRefResponse{ID: r.ID, Name: r.Name, Label: r.Label, URL: r.URL})
	}
	resp.Links = make([]dto.TaskLinkResponse, 0, len(t.Links))
	for _, l := range t.Links {
		resp.Links = append(resp.Links, dto.TaskLinkResponse{TaskID: l.TaskID, LinkedTaskID: l.LinkedTaskID, LinkType: l.LinkType})
	}
	return resp
}

func ToNoteResponse(n entity.Note) dto.NoteResponse {
	return dto.NoteResponse{ID: n.ID, ProjectID: n.ProjectID, RepositoryID: n.RepositoryID, Title: n.Title, Content: n.Content, CreatedAt: n.CreatedAt, UpdatedAt: n.UpdatedAt}
}

func ToReleaseResponse(r entity.Release) dto.ReleaseResponse {
	return dto.ReleaseResponse{ID: r.ID, ProjectID: r.ProjectID, Version: r.Version, Description: r.Description, ReleasedAt: r.ReleasedAt, CreatedAt: r.CreatedAt}
}

func ToFileResponse(f entity.File) dto.FileResponse {
	return dto.FileResponse{ID: f.ID, ProjectID: f.ProjectID, DecompositionID: f.DecompositionID, Name: f.Name, CreatedAt: f.CreatedAt}
}

// ToChecklistItemResponse преобразует доменный пункт чек-листа в representation.
func ToChecklistItemResponse(i entity.ChecklistItem) dto.ChecklistItemResponse {
	return dto.ChecklistItemResponse{ID: i.ID, ProjectID: i.ProjectID, Section: i.Section, Text: i.Text, Position: i.Position}
}

func ToEntityTask(req dto.TaskRequest, decompositionID int64) entity.Task {
	t := entity.Task{
		DecompositionID:  decompositionID,
		ProjectID:        req.ProjectID,
		BranchID:         req.BranchID,
		RepositoryIDs:    req.RepositoryIDs,
		LabelIDs:         req.LabelIDs,
		Title:            req.Title,
		TaskType:         entity.TaskType(req.TaskType),
		Description:      req.Description,
		Scope:            req.Scope,
		DOD:              req.DOD,
		WorkArea:         req.WorkArea,
		EstimateWork:     req.EstimateWork,
		EstimateReview:   req.EstimateReview,
		StartDate:        req.StartDate,
		EndDate:          req.EndDate,
		Checklist:        req.Checklist,
		ExternalJiraKey:  req.ExternalJiraKey,
		ExternalLinkType: req.ExternalLinkType,
		Info:             req.Info,
		ExtraInfo:        req.ExtraInfo,
		ExtraScope:       req.ExtraScope,
		ExtraDod:         req.ExtraDod,
	}
	t.Refs = make([]entity.TaskRef, 0, len(req.Refs))
	for _, r := range req.Refs {
		t.Refs = append(t.Refs, entity.TaskRef{Name: r.Name, Label: r.Label, URL: r.URL})
	}
	t.Links = make([]entity.TaskLink, 0, len(req.Links))
	for _, l := range req.Links {
		t.Links = append(t.Links, entity.TaskLink{LinkedTaskID: l.LinkedTaskID, LinkType: l.LinkType})
	}
	return t
}
