package v1

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/kshart/letsgo-28112026/internal/controller/restapi/v1/request"
	_ "github.com/kshart/letsgo-28112026/internal/controller/restapi/v1/response"
	"github.com/kshart/letsgo-28112026/internal/entity"

	"github.com/gofiber/fiber/v3"
)

// @Summary     Get notes
// @Description Get list note
// @ID          note-list
// @Tags        notes
// @Produce     json
// @Param       page     query    uint      false "Page index" default(0)
// @Param       perPage  query    uint      false "Items per page"  default(10)
// @Param       fts      query    string    false "Full text search"
// @Success     200 {object} []entity.Note
// @Failure     401 {object} response.Error
// @Failure     404 {object} response.Error
// @Failure     500 {object} response.Error
// @Security    BearerAuth
// @Router      /notes [get]
func (r *V1) noteSearch(ctx fiber.Ctx) error {
	_, ok := ctx.Locals("userID").(string)
	if !ok {
		return errorResponse(ctx, http.StatusUnauthorized, "unauthorized")
	}

	page, err := strconv.ParseUint(ctx.Query("page", "0"), 10, 16)
	if err != nil {
		page = 0
	}

	perPage, err := strconv.ParseUint(ctx.Query("perPage", "10"), 10, 8)
	if err != nil {
		perPage = 10
	}

	fts := ctx.Query("fts", "")

	var notes []entity.Note
	notes, err = r.n.Search(ctx.Context(), uint(page), uint(perPage), fts)
	if err != nil {
		r.l.Error(err, "restapi - v1 - noteSearch")

		return errorResponse(ctx, http.StatusInternalServerError, "internal server error")
	}

	return ctx.Status(http.StatusOK).JSON(notes)
}

// @Summary     Create note
// @Description Create note
// @ID          note-create
// @Tags        notes
// @Accept      json
// @Produce     json
// @Param       request body     request.NoteSave true "Note fields"
// @Success     200     {object} entity.Note
// @Failure     400     {object} response.Error
// @Failure     401     {object} response.Error
// @Failure     500     {object} response.Error
// @Router      /notes [post]
func (r *V1) noteCreate(ctx fiber.Ctx) error {
	userID, ok := ctx.Locals("userID").(string)
	if !ok {
		return errorResponse(ctx, http.StatusUnauthorized, "unauthorized")
	}

	var body request.NoteSave

	if err := ctx.Bind().Body(&body); err != nil {
		r.l.Error(err, "restapi - v1 - noteCreate")

		return errorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
	}

	if err := r.v.Struct(body); err != nil {
		r.l.Error(err, "restapi - v1 - noteCreate")

		return errorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
	}

	todos := make([]entity.NoteTodo, len(body.Todos))
	for i, todo := range body.Todos {
		todos[i] = entity.NoteTodo(todo)
	}

	note, err := r.n.Create(ctx.Context(), userID, body.Title, todos)
	if err != nil {
		r.l.Error(err, "restapi - v1 - noteCreate")

		if errors.Is(err, entity.ErrInvalidCredentials) {
			return errorResponse(ctx, http.StatusUnauthorized, "invalid credentials")
		}

		return errorResponse(ctx, http.StatusInternalServerError, "internal server error")
	}

	return ctx.Status(http.StatusOK).JSON(note)
}

// @Summary     Get note
// @Description Get note by uuid
// @ID          note-get
// @Tags        notes
// @Produce     json
// @Param       uuid query    string      true "Note uuid"
// @Success     200  {object} entity.Note
// @Failure     401  {object} response.Error
// @Failure     404  {object} response.Error
// @Failure     500  {object} response.Error
// @Security    BearerAuth
// @Router      /notes/{uuid} [get]
func (r *V1) noteGet(ctx fiber.Ctx) error {
	_, ok := ctx.Locals("userID").(string)
	if !ok {
		return errorResponse(ctx, http.StatusUnauthorized, "unauthorized")
	}

	uuid := ctx.Params("uuid")

	note, err := r.n.Get(ctx.Context(), uuid)
	if err != nil {
		r.l.Error(err, "restapi - v1 - noteGet")

		return errorResponse(ctx, http.StatusInternalServerError, "internal server error")
	}

	return ctx.Status(http.StatusOK).JSON(note)
}

// @Summary     Update note
// @Description Update note by uuid
// @ID          note-update
// @Tags        notes
// @Produce     json
// @Param       uuid query    string      true "Note uuid"
// @Success     200  {object} entity.Note
// @Failure     401  {object} response.Error
// @Failure     404  {object} response.Error
// @Failure     500  {object} response.Error
// @Security    BearerAuth
// @Router      /notes/{uuid} [put]
func (r *V1) noteUpdate(ctx fiber.Ctx) error {
	_, ok := ctx.Locals("userID").(string)
	if !ok {
		return errorResponse(ctx, http.StatusUnauthorized, "unauthorized")
	}

	uuid := ctx.Params("uuid")

	var body request.NoteSave

	if err := ctx.Bind().Body(&body); err != nil {
		r.l.Error(err, "restapi - v1 - noteUpdate")

		return errorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
	}

	if err := r.v.Struct(body); err != nil {
		r.l.Error(err, "restapi - v1 - noteUpdate")

		return errorResponse(ctx, http.StatusBadRequest, "invalid request body", err.Error())
	}

	todos := make([]entity.NoteTodo, len(body.Todos))
	for i, todo := range body.Todos {
		todos[i] = entity.NoteTodo(todo)
	}

	note, err := r.n.Update(ctx.Context(), uuid, body.Title, todos)
	if err != nil {
		r.l.Error(err, "restapi - v1 - noteUpdate")

		return errorResponse(ctx, http.StatusInternalServerError, "internal server error")
	}

	return ctx.Status(http.StatusOK).JSON(note)
}

// @Summary     Delete note
// @Description Delete note by uuid
// @ID          note-delete
// @Tags        notes
// @Produce     json
// @Param       uuid query    string      true "Note uuid"
// @Success     200  {object} entity.Note
// @Failure     401  {object} response.Error
// @Failure     404  {object} response.Error
// @Failure     500  {object} response.Error
// @Security    BearerAuth
// @Router      /notes/{uuid}/delete [post]
func (r *V1) noteDelete(ctx fiber.Ctx) error {
	_, ok := ctx.Locals("userID").(string)
	if !ok {
		return errorResponse(ctx, http.StatusUnauthorized, "unauthorized")
	}

	uuid := ctx.Params("uuid")

	note, err := r.n.Delete(ctx.Context(), uuid)
	if err != nil {
		r.l.Error(err, "restapi - v1 - noteDelete")

		return errorResponse(ctx, http.StatusInternalServerError, "internal server error")
	}

	return ctx.Status(http.StatusOK).JSON(note)
}
