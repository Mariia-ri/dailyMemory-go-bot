package main

import (
	"fmt"
	"log"
	"os"

	"database/sql"

	_ "github.com/lib/pq"

	"github.com/joho/godotenv"

	"time"

	"gopkg.in/telebot.v3"
)

func initDB() *sql.DB {
	connStr := "host=localhost port=5432 user=postgres password=BaFGhH77kmMD227AABt dbname=postgres sslmode=disable"
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Сталась помилка.", err)
	}

	err = db.Ping()
	if err != nil {
		log.Println("База не відповідає. Спробуй перевірити пароль.", err)
	}

	fmt.Println("Успішно підключено до бази!")
	return db

}

func SaveTask(db *sql.DB, userID int64, text string, category string) {
	query := "INSERT INTO tasks (user_id, content, category) VALUES($1,$2,$3)"
	_, err := db.Exec(query, userID, text, category)
	if err != nil {

		fmt.Println("Помилка при збмреженні", err)
		return
	}
	log.Println("Твої плани успішно додано в категорію:", category)
}

type idea struct {
	Id      int
	Content string
}

func getidea(db *sql.DB) ([]idea, error) {
	rows, err := db.Query("SELECT id, content  FROM  tasks WHERE category = 'idea'") // відправляєм запит до бази
	if err != nil {                                                                  // Перевірка  на помилки. Якщо база недоступна або запит  був неправильний - фунція зупиниться.
		return nil, err //повертаємо помилку
	}
	defer rows.Close() // Закриваємо з'єднання з базою після закінченн роброти з нею

	var ideas []idea // порожній список, який отримаємо з бд. Там будуть збережені ВСІ ідеї

	for rows.Next() { // Циклом проходимо по кожному рядку
		var i idea                                           // змінна, яка зберігатиме одну ідею
		if err := rows.Scan(&i.Id, &i.Content); err != nil { // Скануємо дані з рядка і зберігаємо в змінну і. поилка-повертаємо
			return nil, err
		}
		ideas = append(ideas, i) //додаємо до всього списку оці ідеї з кожного проаналізованого рядка.
	}
	return ideas, nil // Після того, як завершили все сканувати, повераємо отриманий список (ideas) та якщо виникла помилка - повертаємоо її.

}

type plan struct {
	Id      int
	Content string
}

func getplan(db *sql.DB) ([]plan, error) {
	rows, err := db.Query("SELECT id, content FROM tasks WHERE category = 'plan'")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var plans []plan

	for rows.Next() {
		var p plan
		if err := rows.Scan(&p.Id, &p.Content); err != nil {
			return nil, err
		}
		plans = append(plans, p)
	}

	return plans, nil

}

type reminder struct {
	Id      int
	Content string
}

func getreminder(db *sql.DB) ([]reminder, error) {
	rows, err := db.Query("SELECT id, content FROM tasks WHERE category = 'reminder'")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rems []reminder

	for rows.Next() {
		var r reminder
		if err := rows.Scan(&r.Id, &r.Content); err != nil {
			return nil, err
		}
		rems = append(rems, r)
	}
	return rems, nil

}

type birthday struct {
	Id      int
	Content string
}

func getbirthday(db *sql.DB) ([]birthday, error) {
	rows, err := db.Query("SELECT id,  content FROM tasks WHERE category = 'birthday'")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var births []birthday

	for rows.Next() {
		var b birthday
		if err := rows.Scan(&b.Id, &b.Content); err != nil {
			return nil, err

		}
		births = append(births, b)
	}

	return births, nil

}
func main() {

	godotenv.Load()
	token := os.Getenv("BOT_TOKEN")

	db := initDB()
	defer db.Close()

	set := telebot.Settings{
		Token:  token,
		Poller: &telebot.LongPoller{Timeout: 10 * time.Second},
	}

	b, _ := telebot.NewBot(set)

	menu := &telebot.ReplyMarkup{ResizeKeyboard: true}

	btnRead := menu.Text("Перегляд записів")
	btnPlans := menu.Text("Мої плани")
	btnBirthday := menu.Text("Дні народження")
	btnReminder := menu.Text("Нагадування")
	btnIdea := menu.Text("Нова ідея")

	read_menu := &telebot.ReplyMarkup{}

	btnPlansR := read_menu.Data("Плани", "show_plans_unique_key")
	btnBirthdayR := read_menu.Data("Дні народження", "show_birthdays_unique_key")
	btnReminderR := read_menu.Data("Нагадування", "show_reminders_unique_key")
	btnIdeaR := read_menu.Data("Ідеї", "show_ideas_unique_key")

	menu.Reply(
		menu.Row(btnRead),
		menu.Row(btnBirthday, btnPlans),
		menu.Row(btnReminder, btnIdea),
	)

	read_menu.Inline(
		read_menu.Row(btnBirthdayR),
		read_menu.Row(btnPlansR),
		read_menu.Row(btnReminderR),
		read_menu.Row(btnIdeaR),
	)

	b.Handle(&btnIdeaR, func(chat telebot.Context) error {
		idea, err := getidea(db)
		if err != nil {
			return chat.Send("Помилка при отриманні списку ідей")
		}

		if len(idea) == 0 {
			return chat.Send("У вас поки немає жодної ідеї.")
		}

		var response string          //змінна в яку ми будемо додавати всі ідеї в один рядок
		for _, ideas := range idea { // проходимо циклом по кожній ідеї
			response += "💡" + ideas.Content + "\n"
		}

		return chat.Send(response) // Відправляємо всі ідеї в одному тексті
	})

	b.Handle(&btnPlansR, func(chat telebot.Context) error {
		plan, err := getplan(db)
		if err != nil {
			return chat.Send("Помилка при отриманні списку планів.")
		}

		if len(plan) == 0 {
			return chat.Send("У вас поки немає ніяких планів.")
		}

		var response string
		for _, plans := range plan {
			response += "📃" + plans.Content + "\n"
		}

		return chat.Send(response)
	})

	b.Handle(&btnReminderR, func(chat telebot.Context) error {
		reminder, err := getreminder(db)
		if err != nil {
			return chat.Send("Помилка при отриманні списку всіх нагадувань")
		}
		if len(reminder) == 0 {
			chat.Send("Ви ще не додали ніяких нагадувань")
		}

		var response string
		for _, rems := range reminder {
			response += "🔔" + rems.Content + "\n"
		}

		return chat.Send(response)
	})

	b.Handle(&btnBirthdayR, func(chat telebot.Context) error {
		birthday, err := getbirthday(db)
		if err != nil {
			return chat.Send("Помилка при отриманні списку днів нарродження")
		}

		if len(birthday) == 0 {
			chat.Send("У вас поки немає записаних днів народження.")
		}

		var response string
		for _, births := range birthday {
			response += "🎉" + births.Content + "\n"
		}

		return chat.Send(response)

	})

	var currentStatus = make(map[int64]string)

	b.Handle(&btnBirthday, func(chat telebot.Context) error {
		userid := chat.Sender().ID
		currentStatus[userid] = "waiting_birth"
		return chat.Send("Хочеш записати нове день народження? ")
	})

	b.Handle(&btnIdea, func(chat telebot.Context) error {
		userid := chat.Sender().ID
		currentStatus[userid] = "waiting_idea"
		return chat.Send("Чекаю на твої ідеї!")
	})

	b.Handle(&btnPlans, func(chat telebot.Context) error {
		userid := chat.Sender().ID
		currentStatus[userid] = "waiting_plan"
		return chat.Send("Чекаю на твої плани!")
	})

	b.Handle(&btnReminder, func(chat telebot.Context) error {
		userid := chat.Sender().ID
		currentStatus[userid] = "waiting_rem"
		return chat.Send("В тебе є нове нагадування?")
	})

	b.Handle(&btnRead, func(chat telebot.Context) error {
		userid := chat.Sender().ID
		currentStatus[userid] = "waiting_read"
		return chat.Send("Що саме ви бажаєте прочитати?")
	})

	b.Handle(telebot.OnText, func(c telebot.Context) error { // наші вуха
		userID := c.Sender().ID
		text := c.Message().Text

		status := currentStatus[userID]

		if status == "waiting_birth" {
			SaveTask(db, userID, text, "birthday")
			currentStatus[userID] = ""
			return c.Send("Успішно збережено!", menu)
		}

		if status == "waiting_idea" {
			SaveTask(db, userID, text, "idea")
			currentStatus[userID] = ""
			return c.Send("Успішно збережено!", menu)
		}

		if status == "waiting_plan" {
			SaveTask(db, userID, text, "plan")
			currentStatus[userID] = ""
			return c.Send("Успішно збережено!", menu)
		}

		if status == "waiting_rem" {
			SaveTask(db, userID, text, "reminder")
			currentStatus[userID] = ""
			return c.Send("успішно збережено", menu)
		}

		return c.Send("Скористайся меню, щоб я знав, що конкретно ви хочете зберети!")
	})

	b.Handle("/start", func(chat telebot.Context) error {
		return chat.Send("HI dear user!", menu)
	})

	b.Handle(&btnRead, func(chat telebot.Context) error {
		return chat.Send("Оберіть категорію, з якої бажаєте переглянути записи:", read_menu)
	})

	b.Start()
}
