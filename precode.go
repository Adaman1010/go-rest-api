package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
)

// Task ...
type Task struct {
	ID           string   `json:"id"`
	Description  string   `json:"description"`
	Note         string   `json:"note"`
	Applications []string `json:"applications"`
}

var tasks = map[string]Task{
	"1": {
		ID:          "1",
		Description: "Сделать финальное задание темы REST API",
		Note:        "Если сегодня сделаю, то завтра будет свободный день. Ура!",
		Applications: []string{
			"VS Code",
			"Terminal",
			"git",
		},
	},
	"2": {
		ID:          "2",
		Description: "Протестировать финальное задание с помощью Postmen",
		Note:        "Лучше это делать в процессе разработки, каждый раз, когда запускаешь сервер и проверяешь хендлер",
		Applications: []string{
			"VS Code",
			"Terminal",
			"git",
			"Postman",
		},
	},
}

func getTasks(w http.ResponseWriter, r *http.Request) { // обработчик GET /artists
	resp, err := json.Marshal(tasks) // превращаем map artists в JSON
	if err != nil {                  // если при сериализации произошла ошибка
		http.Error(w, err.Error(), http.StatusInternalServerError) // отправляем ошибку 500 клиенту
		return                                                     // останавливаем выполнение функции
	}

	w.Header().Set("Content-Type", "application/json") // указываем, что ответ будет в формате JSON
	w.WriteHeader(http.StatusOK)                       // отправляем статус 200 OK
	w.Write(resp)                                      // записываем JSON в тело ответа
}

func postTask(w http.ResponseWriter, r *http.Request) {
	var task Task        // создаём пустую структуру Task
	var buf bytes.Buffer // создаём буфер для чтения тела запроса

	_, err := buf.ReadFrom(r.Body) // читаем тело запроса в буфер
	if err != nil {                // если тело запроса не удалось прочитать
		http.Error(w, err.Error(), http.StatusBadRequest) // отправляем ошибку 400
		return                                            // останавливаем выполнение функции
	}

	if err = json.Unmarshal(buf.Bytes(), &task); err != nil { // превращаем JSON из тела запроса в Go-структуру
		http.Error(w, err.Error(), http.StatusBadRequest) // если JSON неправильный, отправляем ошибку 400
		return                                            // останавливаем выполнение функции
	}

	tasks[task.ID] = task // сохраняем новую задачу в map по его ID

	w.Header().Set("Content-Type", "text/plain; charset=utf-8") // указываем, что ответ будет JSON
	w.WriteHeader(http.StatusCreated)                           // отправляем статус 201 Created
	w.Write([]byte("Задача успешно создана"))
}

func getTask(w http.ResponseWriter, r *http.Request) { // обработчик GET /artist/{id}
	id := chi.URLParam(r, "id") // достаём id из URL

	task, ok := tasks[id] // ищем артиста в map по id
	if !ok {              // если артист не найден
		http.Error(w, "Задача не найдена", http.StatusNotFound) // отправляем ошибку 404
		return                                                  // останавливаем выполнение функции
	}

	resp, err := json.Marshal(task) // превращаем найденного артиста в JSON
	if err != nil {                 // если произошла ошибка сериализации
		http.Error(w, err.Error(), http.StatusBadRequest) // отправляем ошибку 400
		return                                            // останавливаем выполнение функции
	}

	w.Header().Set("Content-Type", "application/json") // указываем, что ответ будет JSON
	w.WriteHeader(http.StatusOK)                       // отправляем статус 200 OK
	w.Write(resp)                                      // записываем JSON в тело ответа
}

func deleteTask(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	_, ok := tasks[id] // ищем артиста в map по id
	if !ok {           // если артист не найден
		http.Error(w, "Задача не найдена", http.StatusNotFound) // отправляем ошибку 404
		return                                                  // останавливаем выполнение функции
	}
	delete(tasks, id)
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Задача успешно удалена"))

}

func main() {
	r := chi.NewRouter()

	// здесь регистрируйте ваши обработчики
	// ...
	r.Get("/tasks", getTasks)
	r.Post("/tasks", postTask)
	r.Get("/task/{id}", getTask)
	r.Delete("/task/{id}", deleteTask)
	if err := http.ListenAndServe(":8081", r); err != nil {
		fmt.Printf("Ошибка при запуске сервера: %s", err.Error())
		return
	}
}
