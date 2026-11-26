package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestGetTasks(t *testing.T) {
	req := httptest.NewRequest(
		http.MethodGet,
		"/projects",
		nil,
	)

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to open sqlmock database: %s", err)
	}
	defer db.Close()

	rows := sqlmock.NewRows([]string{"id", "name", "description", "link"}).AddRow(1, "test", "", "")

	mock.ExpectQuery("SELECT id, name, description, link FROM projects;").WillReturnRows(rows)

	env := &Env{db: db}

	recorder := httptest.NewRecorder()

	handler := http.HandlerFunc(env.getProjects)
	handler.ServeHTTP(recorder, req)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %s", err)
	}

	if recorder.Code != http.StatusOK {
		t.Errorf(
			"expected status 200, got %d",
			recorder.Code,
		)
	}
}
