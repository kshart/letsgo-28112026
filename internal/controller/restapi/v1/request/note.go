package request

// TodoSave -.
type TodoSave struct {
	Description string `json:"description" validate:"required,min=1,max=128" example:"Some Todo"`
	Checked     bool   `json:"checked"     validate:"required,boolean"       example:"false"`
} // @name v1.TodoSave

// NoteSave -.
type NoteSave struct {
	Title string     `json:"title" validate:"required,min=1,max=512" example:"Заголовок"`
	Todos []TodoSave `json:"todos" validate:"required,max=32"`
} // @name v1.NoteSave
