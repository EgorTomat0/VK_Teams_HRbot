package departments

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5"
)

type DepartmentRepo struct {
	conn *pgx.Conn
}

func (d DepartmentRepo) GetIdByName(ctx context.Context, name string) (int, error) {
	fmt.Println(name)
	rows, _ := d.conn.Query(ctx, `SELECT id FROM departments where name = $1`, name)
	fmt.Println(rows)
	var id int
	for rows.Next() {
		rows.Scan(&id)
	}
	fmt.Println(id)
	return id, nil
}

func (d DepartmentRepo) GetAllDepartments(ctx context.Context) ([]string, error) {
	rows, _ := d.conn.Query(ctx, `SELECT name FROM departments`)
	var result []string
	var name string
	for rows.Next() {
		rows.Scan(&name)
		result = append(result, name)
	}
	return result, nil
}

func NewDepartmentRepo(conn *pgx.Conn) DepartmentRepo {
	return DepartmentRepo{conn: conn}
}
