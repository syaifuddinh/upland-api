package repository

import (
	"net/http"
	"github.com/gofiber/fiber/v2"
	"github.com/syaifuddinh/upland-api/internal/model"
)

type NoteRepositoryInterface struct {
	Notes []model.NoteProps
	LastID int
}

type NoteRepositoryMethod interface {
	Get(sort string) ([]model.NoteProps)
	Show(id int) (model.NoteProps, error)
	Store(content string) error	
	Update(id int, content string) error	
	Destroy(id int) error
}

func NewNoteRepository() NoteRepositoryMethod {
	return &NoteRepositoryInterface{
		Notes: []model.NoteProps{
			{
				ID: 1,
				Content: "Author: Didin",
			},
		},
		LastID: 1,
	}
}

func (r *NoteRepositoryInterface) Get(sort string) ([]model.NoteProps) {
	if sort == "desc" {
		var notesDesc []model.NoteProps

		for i := len(r.Notes) - 1; i >= 0; i-- {
			notesDesc = append(notesDesc, r.Notes[i])
		}

		return notesDesc
	} else {
		return r.Notes	
	}
}

func (r *NoteRepositoryInterface) Show(id int) (model.NoteProps, error) {
	for _, note := range r.Notes {
		if note.ID == id {
			return note, nil
		}
	}	

	return model.NoteProps{}, fiber.NewError(http.StatusNotFound, "Note not found")
}

func (r *NoteRepositoryInterface) Update(id int, content string) error {
	for i, note := range r.Notes {
		if note.ID == id {
			r.Notes[i].Content = content
			return nil
		}
	}	

	return fiber.NewError(http.StatusNotFound, "Note not found")
}

func (r *NoteRepositoryInterface) Destroy(id int) error {
	for i, note := range r.Notes {
		if note.ID == id {
			r.Notes = append(r.Notes[:i], r.Notes[i+1:]...)
			return nil
		}
	}	

	return fiber.NewError(http.StatusNotFound, "Note not found")
}

func (r *NoteRepositoryInterface) Store(content string) error {
	newID := r.LastID + 1

	newNote := model.NoteProps{
		ID: newID,
		Content: content,
	}

	r.Notes = append(r.Notes, newNote)
	r.LastID = newID

	return nil
}

