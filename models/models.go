package models

import (
	"database/sql"
	"time"

	"github.com/beego/beego/v2/client/orm"
	_ "github.com/lib/pq"
)

// DB - oddiy SQL so'rovlari uchun (driver.go ishlatadi).
// Beego ORM ochgan ulanish havzasidan olinadi.
var DB *sql.DB

// ==========================================
// FOYDALANUVCHILAR
// ==========================================

type User struct {
	Id       int64     `orm:"pk"`
	Name     string    `orm:"size(160)"`
	Username string    `orm:"size(64)"`
	Joined   time.Time `orm:"auto_now_add;type(datetime)"`
}

func (*User) TableName() string {
	return "bot_users"
}

// ==========================================
// HAYDOVCHILAR
// ==========================================

type Driver struct {
	Id         int64     `orm:"pk"` // Telegram ID
	Name       string    `orm:"size(160)"`
	Phone      string    `orm:"size(20)"`
	Username   string    `orm:"size(64)"`
	CarModel   string    `orm:"size(100)"`
	CarNumber  string    `orm:"size(20)"`
	Status     string    `orm:"size(16)"` // pending, approved, blocked, rejected
	Created    time.Time `orm:"auto_now_add;type(datetime)"`
	Approved   time.Time `orm:"null;type(datetime)"`
	ApprovedBy int64
}

func (*Driver) TableName() string {
	return "bot_drivers"
}

// ==========================================
// YO'LOVCHI BUYURTMALARI
// ==========================================

type Order struct {
	Id       int `orm:"auto"`
	UserId   int64
	UserName string `orm:"size(160)"`
	Phone    string `orm:"size(20)"`
	Route    string `orm:"size(120)"`
	Seats    int
	Total    int64
	DriverId int64
	Status   string    `orm:"size(20)"` // new, accepted, completed, cancelled
	Created  time.Time `orm:"auto_now_add;type(datetime)"`
}

func (*Order) TableName() string {
	return "bot_orders"
}

// ==========================================
// YO'NALISHLAR VA NARXLAR
// ==========================================

type Route struct {
	Id        int    `orm:"auto"`
	Title     string `orm:"size(120);unique"`
	Price     int64
	Active    bool      `orm:"default(true)"`
	UpdatedAt time.Time `orm:"auto_now;type(datetime)"`
}

func (*Route) TableName() string {
	return "bot_routes"
}

// ==========================================
// GURUHLAR VA KANALLAR
// ==========================================

type Group struct {
	Id       int64     `orm:"pk"`
	Title    string    `orm:"size(200)"`
	Username string    `orm:"size(64)"`
	Kind     string    `orm:"size(16)"`
	Active   bool      `orm:"default(true)"`
	Created  time.Time `orm:"auto_now_add;type(datetime)"`
}

func (*Group) TableName() string {
	return "bot_groups"
}

// ==========================================
// TAKSI E'LONLARI
// ==========================================

type Post struct {
	Id        int `orm:"auto"`
	DriverId  int64
	GroupId   int64
	MessageId int
	Text      string    `orm:"type(text)"`
	Phone     string    `orm:"size(20)"`
	Route     string    `orm:"size(120)"`
	Created   time.Time `orm:"auto_now_add;type(datetime)"`
}

func (*Post) TableName() string {
	return "bot_posts"
}

// ==========================================
// ADMINLAR
// ==========================================

type Admin struct {
	Id      int64     `orm:"pk"` // Telegram ID
	Name    string    `orm:"size(160)"`
	Role    string    `orm:"size(20)"` // owner, admin
	Created time.Time `orm:"auto_now_add;type(datetime)"`
}

func (*Admin) TableName() string {
	return "bot_admins"
}

// ==========================================
// INIT
// ==========================================

func Init(dsn string) error {
	if err := orm.RegisterDriver("postgres", orm.DRPostgres); err != nil {
		// Driver avval ro'yxatdan o'tgan bo'lsa, davom etamiz.
	}

	if err := orm.RegisterDataBase("default", "postgres", dsn); err != nil {
		return err
	}

	orm.RegisterModel(
		new(User),
		new(Driver),
		new(Order),
		new(Route),
		new(Group),
		new(Post),
		new(Admin),
	)

	if err := orm.RunSyncdb("default", false, true); err != nil {
		return err
	}

	// Oddiy SQL uchun ulanishni olamiz
	db, err := orm.GetDB("default")
	if err != nil {
		return err
	}
	DB = db

	o := orm.NewOrm()

	routes := []string{
		"📍 Farg'ona → Beshariq",
		"📍 Beshariq → Farg'ona",
	}

	for _, title := range routes {
		exists := o.QueryTable(new(Route)).
			Filter("Title", title).
			Exist()

		if !exists {
			_, err := o.Insert(&Route{
				Title:  title,
				Price:  0,
				Active: true,
			})
			if err != nil {
				return err
			}
		}
	}

	return nil
}
