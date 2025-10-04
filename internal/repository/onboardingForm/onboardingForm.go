package onboardingForm

import (
	"VK_Teams_HRbot/internal/models"
	"VK_Teams_HRbot/internal/repository/user"
	"context"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v5"
	"log"
)

type OnboardingFormRepo struct {
	conn     *pgx.Conn
	userRepo user.UserRepository
}

func (o *OnboardingFormRepo) GetForm(ctx context.Context, department string) (*models.OnboardingForm, error) {
	q := `SELECT onboarding_form_id FROM departments WHERE name = $1`
	rows, err := o.conn.Query(ctx, q, department)
	var formId int
	for rows.Next() {
		err = rows.Scan(&formId)
	}
	q = `SELECT survey FROM onboarding_form WHERE id = $1 FETCH FIRST 1 ROWS ONLY`
	row, err := o.conn.Query(ctx, q, formId)
	if err != nil {
		return nil, err
	}
	defer row.Close()
	var form models.OnboardingForm
	var jsonData []byte
	for row.Next() {
		err = row.Scan(&jsonData)
		if err != nil {
			log.Println(err, "after scan")
			return nil, err
		}
	}
	if err := json.Unmarshal(jsonData, &form.Survey); err != nil {
		log.Println(err, "after unmarshal")
	}
	return &form, nil
}

func (o *OnboardingFormRepo) CreateForm(ctx context.Context, department string, form models.Survey) (int, error) {
	var onboardingForm models.OnboardingForm
	q := `INSERT INTO onboarding_form (survey) VALUES ($1) RETURNING id`
	if err := o.conn.QueryRow(ctx, q, form).Scan(&onboardingForm.Id); err != nil {
		return 0, err
	}
	q = `UPDATE departments SET onboarding_form_id = $1 WHERE name = $2`
	fmt.Println(q, department, len(department))
	ex, err := o.conn.Exec(ctx, q, onboardingForm.Id, department)
	fmt.Println(ex)
	if err != nil {
		log.Println(err, "update")
		return 0, err
	}
	return onboardingForm.Id, nil
}

func NewOnboardingFormRepo(userRepo user.UserRepository, conn *pgx.Conn) OnboardingFormRepo {
	return OnboardingFormRepo{userRepo: userRepo, conn: conn}
}
