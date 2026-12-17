package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"sync"
	"time"

	"taksi/models"

	beego "github.com/beego/beego/v2/server/web"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Session struct {
	Step      string
	Name      string
	Phone     string
	CarModel  string
	CarNumber string
	Photo     string
	Route     string
	Seats     int
	Departure string
	Note      string
}

var (
	bot      *tgbotapi.BotAPI
	adminID  int64
	botToken string

	sessions = make(map[int64]*Session)
	mu       sync.Mutex
)

func getConfig(key string) string {
	v, err := beego.AppConfig.String(key)
	if err == nil && strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	return ""
}

func isAdmin(id int64) bool {
	return id == adminID
}

func isApprovedDriver(id int64) bool {
	if models.DB == nil {
		return false
	}
	var status string
	err := models.DB.QueryRow(
		"SELECT status FROM bot_drivers WHERE id=$1", id,
	).Scan(&status)
	return err == nil && status == "approved"
}

func getSession(id int64) *Session {
	mu.Lock()
	defer mu.Unlock()

	if sessions[id] == nil {
		sessions[id] = &Session{}
	}
	return sessions[id]
}

func clearSession(id int64) {
	mu.Lock()
	defer mu.Unlock()
	delete(sessions, id)
	log.Printf("[SESSION] user=%d session tozalandi", id)
}

func send(chatID int64, text string, markup interface{}) {
	if bot == nil {
		log.Printf("[SEND ERROR] bot nil, chat=%d", chatID)
		return
	}

	msg := tgbotapi.NewMessage(chatID, text)
	msg.ParseMode = "HTML"

	switch v := markup.(type) {
	case tgbotapi.ReplyKeyboardMarkup:
		msg.ReplyMarkup = v
	case *tgbotapi.ReplyKeyboardMarkup:
		if v != nil {
			msg.ReplyMarkup = *v
		}
	case tgbotapi.InlineKeyboardMarkup:
		msg.ReplyMarkup = v
	case *tgbotapi.InlineKeyboardMarkup:
		if v != nil {
			msg.ReplyMarkup = *v
		}
	}

	sentMsg, err := bot.Send(msg)
	if err != nil {
		log.Printf("[SEND ERROR] chat=%d xato: %v", chatID, err)
		return
	}
	log.Printf("[SEND OK] chat=%d msg_id=%d", chatID, sentMsg.MessageID)
}

func userMenu(userID int64) tgbotapi.ReplyKeyboardMarkup {
	firstBtn := "📝 Ariza yuborish"
	if isApprovedDriver(userID) {
		firstBtn = "📢 E'lon joylash"
	}

	kb := tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton(firstBtn),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("📞 Aloqa"),
			tgbotapi.NewKeyboardButton("ℹ️ Ma'lumot"),
		),
	)
	kb.ResizeKeyboard = true
	return kb
}

func adminMenu() tgbotapi.ReplyKeyboardMarkup {
	kb := tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("📢 E'lon joylash"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("📋 Haydovchi arizalari"),
			tgbotapi.NewKeyboardButton("🚖 Haydovchilar"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("📡 Kanallar/guruhlar"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("🚫 Bloklash"),
			tgbotapi.NewKeyboardButton("📊 Statistika"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("📨 Xabar yuborish"),
		),
	)
	kb.ResizeKeyboard = true
	return kb
}

func cancelReplyMenu() tgbotapi.ReplyKeyboardMarkup {
	kb := tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("❌ Bekor qilish"),
		),
	)
	kb.ResizeKeyboard = true
	return kb
}

func routeKeyboard() tgbotapi.InlineKeyboardMarkup {
	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(
				"📍 Farg‘ona → Beshariq", "route:fb",
			),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(
				"📍 Beshariq → Farg‘ona", "route:bf",
			),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("❌ Bekor qilish", "cancel"),
		),
	)
}

func sendStart(chatID, userID int64) {
	log.Printf("[START] chat=%d user=%d isAdmin=%v approvedDriver=%v", chatID, userID, isAdmin(userID), isApprovedDriver(userID))
	clearSession(userID)

	if isAdmin(userID) {
		text := "👑 <b>ASOSIY ADMIN PANELI</b>\n" +
			"━━━━━━━━━━━━━━━━━━━━━━\n" +
			"🚕 <i>Farg‘ona — Beshariq taksi xizmati</i>\n\n" +
			"Kerakli bo‘limni pastki menyudan tanlang 👇"
		send(chatID, text, adminMenu())
		return
	}

	text := "╔══════════════════════╗\n" +
		"   🚕 <b>FARG‘ONA — BESHARIQ</b>\n" +
		"          <i>Taksi Xizmati</i>\n" +
		"╚══════════════════════╝\n\n" +
		"Assalomu alaykum! Xush kelibsiz.\n\n" +
		"• <b>Haydovchilar</b> — ariza yuboring va tasdiqlangach\n" +
		"  barcha kanallarga tezda e'lon joylang.\n" +
		"• <b>Aloqa</b> — admin bilan bog‘lanish.\n\n" +
		"Kerakli bo‘limni tanlang 👇"

	send(chatID, text, userMenu(userID))
}

func isBlocked(id int64) bool {
	if models.DB == nil {
		log.Println("[DB WARN] models.DB nil (isBlocked)")
		return false
	}
	var exists bool
	err := models.DB.QueryRow(
		"SELECT EXISTS(SELECT 1 FROM bot_blocks WHERE user_id=$1)",
		id,
	).Scan(&exists)
	if err != nil {
		log.Printf("[DB ERR] isBlocked user=%d: %v", id, err)
		return false
	}
	return exists
}

func blockUser(id int64) error {
	log.Printf("[BLOCK] user=%d bloklanmoqda", id)
	_, err := models.DB.Exec(`
		INSERT INTO bot_blocks(user_id, created)
		VALUES($1, NOW())
		ON CONFLICT(user_id) DO NOTHING
	`, id)
	return err
}

func unblockUser(id int64) error {
	log.Printf("[UNBLOCK] user=%d blokdan chiqarilmoqda", id)
	_, err := models.DB.Exec(
		"DELETE FROM bot_blocks WHERE user_id=$1", id,
	)
	return err
}

func startDriver(chatID, userID int64) {
	log.Printf("[DRIVER START] chat=%d user=%d", chatID, userID)
	clearSession(userID)
	s := getSession(userID)
	s.Step = "driver_name"

	send(chatID,
		"📝 <b>HAYDOVCHILIK UCHUN ARIZA</b>\n"+
			"━━━━━━━━━━━━━━━━━━━━━━\n"+
			"Quyidagi ma'lumotlarni ketma-ket kiriting:\n\n"+
			"  1️⃣ Ism va familiya\n"+
			"  2️⃣ Telefon raqam\n"+
			"  3️⃣ Mashina modeli\n"+
			"  4️⃣ Mashina davlat raqami\n"+
			"  5️⃣ Mashina rasmi\n\n"+
			"━━━━━━━━━━━━━━━━━━━━━━\n"+
			"▶️ <b>1 / 5-qadam:</b>\n"+
			"Ism va familiyangizni kiriting:",
		cancelReplyMenu(),
	)
}

func startAdFlow(chatID, userID int64) {
	log.Printf("[AD START] chat=%d user=%d -> step=ad_route", userID, chatID)
	clearSession(userID)
	s := getSession(userID)
	s.Step = "ad_route"
	send(chatID,
		"📢 <b>E'LON JOYLASH</b>\n"+
			"━━━━━━━━━━━━━━━━━━━━━━\n"+
			"📍 Yo‘nalishni tanlang:",
		routeKeyboard(),
	)
}

func saveDriver(user *tgbotapi.User, s *Session) error {
	log.Printf("[DRIVER SAVE] user=%d name=%q phone=%q car=%q num=%q photo=%q", user.ID, s.Name, s.Phone, s.CarModel, s.CarNumber, s.Photo)
	_, err := models.DB.Exec(`
		INSERT INTO bot_drivers
		(id, name, phone, username, car_model, car_number,
		 status, created, photo_file_id)
		VALUES($1,$2,$3,$4,$5,$6,'pending',NOW(),$7)
		ON CONFLICT(id) DO UPDATE SET
		name=EXCLUDED.name,
		phone=EXCLUDED.phone,
		username=EXCLUDED.username,
		car_model=EXCLUDED.car_model,
		car_number=EXCLUDED.car_number,
		photo_file_id=EXCLUDED.photo_file_id,
		status='pending'
	`, user.ID, s.Name, s.Phone, user.UserName,
		s.CarModel, s.CarNumber, s.Photo)

	return err
}

func notifyAdminDriver(user *tgbotapi.User, s *Session) {
	log.Printf("[NOTIFY ADMIN] driver_user=%d admin=%d photo=%q", user.ID, adminID, s.Photo)
	username := "Mavjud emas"
	if user.UserName != "" {
		username = "@" + strings.TrimPrefix(user.UserName, "@")
	}

	text := "🚖 <b>YANGI HAYDOVCHI ARIZASI</b>\n" +
		"━━━━━━━━━━━━━━━━━━━━━━\n" +
		"👤 <b>Ism:</b> " + html(s.Name) + "\n" +
		"📞 <b>Telefon:</b> <code>" + html(s.Phone) + "</code>\n" +
		"🚗 <b>Mashina:</b> " + html(s.CarModel) + "\n" +
		"🔢 <b>Raqami:</b> <code>" + html(s.CarNumber) + "</code>\n" +
		"━━━━━━━━━━━━━━━━━━━━━━\n" +
		"✈️ <b>Telegram:</b> " + html(username) + "\n" +
		fmt.Sprintf("🆔 <b>ID:</b> <code>%d</code>", user.ID)

	kb := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(
				"✅ Tasdiqlash", fmt.Sprintf("driver:approve:%d", user.ID),
			),
			tgbotapi.NewInlineKeyboardButtonData(
				"❌ Rad etish", fmt.Sprintf("driver:reject:%d", user.ID),
			),
		),
	)

	if s.Photo != "" {
		photo := tgbotapi.NewPhoto(adminID, tgbotapi.FileID(s.Photo))
		photo.Caption = text
		photo.ParseMode = "HTML"
		photo.ReplyMarkup = &kb

		sentPhoto, err := bot.Send(photo)
		if err != nil {
			log.Printf("[NOTIFY ADMIN PHOTO ERR] %v", err)
		} else {
			log.Printf("[NOTIFY ADMIN PHOTO OK] msg_id=%d", sentPhoto.MessageID)
		}
	} else {
		send(adminID, text, kb)
	}
}

func handleDriverText(m *tgbotapi.Message) bool {
	s := getSession(m.From.ID)
	if !strings.HasPrefix(s.Step, "driver_") {
		return false
	}

	log.Printf("[DRIVER TEXT] user=%d step=%s text=%q", m.From.ID, s.Step, m.Text)

	if m.Text == "❌ Bekor qilish" {
		clearSession(m.From.ID)
		send(m.Chat.ID, "❌ Ariza bekor qilindi.", userMenu(m.From.ID))
		return true
	}

	switch s.Step {
	case "driver_name":
		if len(strings.TrimSpace(m.Text)) < 3 {
			send(m.Chat.ID, "⚠️ Ism va familiyangizni to‘liq kiriting:", nil)
			return true
		}
		s.Name = strings.TrimSpace(m.Text)
		s.Step = "driver_phone"
		kb := tgbotapi.NewReplyKeyboard(
			tgbotapi.NewKeyboardButtonRow(
				tgbotapi.NewKeyboardButtonContact("📱 Raqamni yuborish"),
			),
			tgbotapi.NewKeyboardButtonRow(
				tgbotapi.NewKeyboardButton("❌ Bekor qilish"),
			),
		)
		kb.ResizeKeyboard = true
		send(m.Chat.ID, "▶️ <b>2 / 5-qadam:</b>\n📞 Telefon raqamingizni yuboring:", kb)

	case "driver_phone":
		phone := strings.TrimSpace(m.Text)
		if m.Contact != nil {
			phone = m.Contact.PhoneNumber
		}
		if phone == "" {
			send(m.Chat.ID, "⚠️ Telefon raqamini yuboring:", nil)
			return true
		}
		s.Phone = phone
		s.Step = "driver_car"
		send(m.Chat.ID, "▶️ <b>3 / 5-qadam:</b>\n🚗 Mashinangiz modelini yozing:", cancelReplyMenu())

	case "driver_car":
		if strings.TrimSpace(m.Text) == "" {
			send(m.Chat.ID, "⚠️ Mashina modelini kiriting:", nil)
			return true
		}
		s.CarModel = strings.TrimSpace(m.Text)
		s.Step = "driver_number"
		send(m.Chat.ID, "▶️ <b>4 / 5-qadam:</b>\n🔢 Mashinangiz davlat raqamini yozing:", cancelReplyMenu())

	case "driver_number":
		if strings.TrimSpace(m.Text) == "" {
			send(m.Chat.ID, "⚠️ Davlat raqamini kiriting:", nil)
			return true
		}
		s.CarNumber = strings.TrimSpace(m.Text)
		s.Step = "driver_photo"
		send(m.Chat.ID, "▶️ <b>5 / 5-qadam:</b>\n📸 Mashinangiz rasmini yuboring:", cancelReplyMenu())
	}

	return true
}

func handleDriverPhoto(m *tgbotapi.Message) bool {
	s := getSession(m.From.ID)
	if s.Step != "driver_photo" {
		return false
	}

	log.Printf("[DRIVER PHOTO] user=%d photo_count=%d", m.From.ID, len(m.Photo))

	if len(m.Photo) == 0 {
		send(m.Chat.ID, "⚠️ Iltimos, mashina rasmini yuboring.", nil)
		return true
	}

	s.Photo = m.Photo[len(m.Photo)-1].FileID

	if err := saveDriver(m.From, s); err != nil {
		log.Printf("[DRIVER SAVE ERR] %v", err)
		send(m.Chat.ID, "❌ Arizani saqlashda xato yuz berdi.", userMenu(m.From.ID))
		clearSession(m.From.ID)
		return true
	}

	notifyAdminDriver(m.From, s)

	clearSession(m.From.ID)
	send(m.Chat.ID,
		"✅ <b>ARIZANGIZ QABUL QILINDI!</b>\n"+
			"━━━━━━━━━━━━━━━━━━━━━━\n"+
			"Asosiy admin arizangizni ko‘rib chiqadi.\n"+
			"Tasdiqlangandan so‘ng sizga xabar beramiz.",
		userMenu(m.From.ID),
	)
	return true
}

func startAddGroupFlow(chatID, userID int64) {
	log.Printf("[GROUP ADD START] user=%d chat=%d", userID, chatID)
	clearSession(userID)
	s := getSession(userID)
	s.Step = "group_id"

	send(chatID,
		"➕ <b>YANGI KANAL YOKI GURUH QO‘SHISH</b>\n"+
			"━━━━━━━━━━━━━━━━━━━━━━\n"+
			"Kanal/guruh <b>ID</b> yoki <b>@username</b> yuboring:\n\n"+
			"<i>Masalan:</i> <code>-1004443316824</code> yoki <code>@kanal_username</code>",
		cancelReplyMenu(),
	)
}

func handleGroupFlowText(m *tgbotapi.Message) bool {
	if !isAdmin(m.From.ID) {
		return false
	}

	s := getSession(m.From.ID)
	if s.Step != "group_id" {
		return false
	}

	log.Printf("[GROUP ID STEP] user=%d text=%q", m.From.ID, m.Text)

	if m.Text == "❌ Bekor qilish" {
		clearSession(m.From.ID)
		send(m.Chat.ID, "❌ Bekor qilindi.", adminMenu())
		return true
	}

	raw := strings.TrimSpace(m.Text)
	if raw == "" {
		send(m.Chat.ID, "📢 Kanal ID yoki @username yuboring:", cancelReplyMenu())
		return true
	}

	var chatCfg tgbotapi.ChatInfoConfig
	if strings.HasPrefix(raw, "@") {
		chatCfg = tgbotapi.ChatInfoConfig{
			ChatConfig: tgbotapi.ChatConfig{SuperGroupUsername: raw},
		}
	} else {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			send(m.Chat.ID, "❌ Noto‘g‘ri ID yoki @username.\n<i>Masalan:</i> <code>-1004443316824</code> yoki <code>@username</code>", cancelReplyMenu())
			return true
		}
		chatCfg = tgbotapi.ChatInfoConfig{
			ChatConfig: tgbotapi.ChatConfig{ChatID: id},
		}
	}

	chatInfo, err := bot.GetChat(chatCfg)
	if err != nil {
		log.Printf("[GROUP GETCHAT ERR] input=%q err=%v", raw, err)
		send(m.Chat.ID,
			"❌ Kanal/guruh ma'lumotini olib bo‘lmadi.\nBot kanal/guruhda admin yoki a'zo ekanligini tekshiring:\n<code>"+html(err.Error())+"</code>",
			cancelReplyMenu(),
		)
		return true
	}

	kind := "group"
	if chatInfo.Type == "channel" {
		kind = "channel"
	}

	title := chatInfo.Title
	if title == "" {
		title = raw
	}

	uname := chatInfo.UserName
	if uname == "" && strings.HasPrefix(raw, "@") {
		uname = strings.TrimPrefix(raw, "@")
	}

	log.Printf("[GROUP SAVE] id=%d title=%q kind=%s uname=%q", chatInfo.ID, title, kind, uname)
	_, err = models.DB.Exec(`
		INSERT INTO bot_groups(id,title,username,kind,active,created)
		VALUES($1,$2,$3,$4,true,NOW())
		ON CONFLICT(id) DO UPDATE SET title=$2,username=$3,kind=$4,active=true
	`, chatInfo.ID, title, uname, kind)

	if err != nil {
		log.Printf("[GROUP SAVE ERR] %v", err)
		send(m.Chat.ID, "❌ Bazaga saqlashda xato: "+html(err.Error()), adminMenu())
		clearSession(m.From.ID)
		return true
	}

	label := "Kanal"
	icon := "📢"
	if kind != "channel" {
		label = "Guruh"
		icon = "👥"
	}

	clearSession(m.From.ID)
	send(m.Chat.ID,
		fmt.Sprintf("✅ <b>%s muvaffaqiyatli qo‘shildi!</b>\n━━━━━━━━━━━━━━━━━━━━━━\n%s <b>Nomi:</b> %s\n🆔 <b>ID:</b> <code>%d</code>",
			label, icon, html(title), chatInfo.ID),
		adminMenu(),
	)
	return true
}

func handleCallback(q *tgbotapi.CallbackQuery) {
	data := q.Data
	userID := q.From.ID
	chatID := q.Message.Chat.ID

	log.Printf("[CALLBACK] user=%d chat=%d data=%q", userID, chatID, data)

	answer := func(text string) {
		_, _ = bot.Request(tgbotapi.NewCallback(q.ID, text))
	}

	if strings.HasPrefix(data, "driver:") ||
		strings.HasPrefix(data, "group:del:") ||
		data == "drivers" || data == "drivers:all" ||
		data == "groups" || data == "stats" ||
		data == "broadcast" || strings.HasPrefix(data, "block:") {
		if !isAdmin(userID) {
			log.Printf("[CALLBACK DENIED] user=%d admin emas", userID)
			answer("Admin huquqi kerak!")
			return
		}
	}

	switch {
	case data == "cancel":
		clearSession(userID)
		answer("Bekor qilindi")
		if isAdmin(userID) {
			send(chatID, "👑 <b>ASOSIY ADMIN PANELI</b>", adminMenu())
		} else {
			send(chatID, "🏠 Bosh menyu:", userMenu(userID))
		}

	case data == "route:fb" || data == "route:bf":
		s := getSession(userID)
		if data == "route:fb" {
			s.Route = "Farg‘ona → Beshariq"
		} else {
			s.Route = "Beshariq → Farg‘ona"
		}
		s.Step = "ad_seats"
		log.Printf("[AD ROUTE] user=%d route=%q -> step=ad_seats", userID, s.Route)
		answer("Yo‘nalish tanlandi")
		send(chatID, "👥 <b>Nechta yo‘lovchi olasiz?</b>\nRaqamni kiriting (1–4):", cancelReplyMenu())

	case strings.HasPrefix(data, "group:del:"):
		gid, err := strconv.ParseInt(strings.TrimPrefix(data, "group:del:"), 10, 64)
		if err != nil {
			answer("ID noto‘g‘ri")
			return
		}
		log.Printf("[GROUP DEL BTN] id=%d", gid)
		_, err = models.DB.Exec("UPDATE bot_groups SET active=false WHERE id=$1", gid)
		if err != nil {
			log.Printf("[GROUP DEL BTN ERR] %v", err)
			answer("O‘chirishda xato")
			return
		}
		answer("O‘chirildi")
		edit := tgbotapi.NewEditMessageText(
			chatID, q.Message.MessageID,
			fmt.Sprintf("🗑 <b>O‘chirildi</b> (ID: <code>%d</code>)", gid),
		)
		edit.ParseMode = "HTML"
		_, _ = bot.Send(edit)

	case strings.HasPrefix(data, "driver:approve:"):
		id, err := strconv.ParseInt(strings.TrimPrefix(data, "driver:approve:"), 10, 64)
		if err != nil {
			answer("ID noto‘g‘ri")
			return
		}
		log.Printf("[DRIVER APPROVE] target=%d", id)
		_, err = models.DB.Exec(
			"UPDATE bot_drivers SET status='approved', approved=NOW(), approved_by=$1 WHERE id=$2",
			adminID, id,
		)
		if err == nil {
			answer("Haydovchi tasdiqlandi")
			send(id,
				"✅ <b>ARIZANGIZ QABUL QILINDI!</b>\n"+
					"━━━━━━━━━━━━━━━━━━━━━━\n"+
					"Endi pastdagi <b>«📢 E'lon joylash»</b> tugmasi orqali\n"+
					"barcha kanallarga bemalol e'lon berishingiz mumkin.",
				userMenu(id),
			)
			if q.Message.Photo != nil && len(q.Message.Photo) > 0 {
				editCap := tgbotapi.NewEditMessageCaption(chatID, q.Message.MessageID, q.Message.Caption+"\n\n✅ <b>Haydovchi tasdiqlandi.</b>")
				editCap.ParseMode = "HTML"
				_, _ = bot.Send(editCap)
			} else {
				edit := tgbotapi.NewEditMessageText(chatID, q.Message.MessageID, "✅ Haydovchi tasdiqlandi.")
				_, _ = bot.Send(edit)
			}
		} else {
			log.Printf("[DRIVER APPROVE ERR] %v", err)
			answer("Bazadagi xato")
		}

	case strings.HasPrefix(data, "driver:reject:"):
		id, err := strconv.ParseInt(strings.TrimPrefix(data, "driver:reject:"), 10, 64)
		if err != nil {
			answer("ID noto‘g‘ri")
			return
		}
		log.Printf("[DRIVER REJECT] target=%d", id)
		_, err = models.DB.Exec(
			"UPDATE bot_drivers SET status='rejected' WHERE id=$1", id,
		)
		if err == nil {
			answer("Ariza rad etildi")
			send(id,
				"❌ <b>ARIZANGIZ RAD ETILDI</b>\n"+
					"━━━━━━━━━━━━━━━━━━━━━━\n"+
					"Ma'lumotlaringizni tekshirib, qaytadan urinib ko‘ring.",
				userMenu(id),
			)
			if q.Message.Photo != nil && len(q.Message.Photo) > 0 {
				editCap := tgbotapi.NewEditMessageCaption(chatID, q.Message.MessageID, q.Message.Caption+"\n\n❌ <b>Ariza rad etildi.</b>")
				editCap.ParseMode = "HTML"
				_, _ = bot.Send(editCap)
			} else {
				edit := tgbotapi.NewEditMessageText(chatID, q.Message.MessageID, "❌ Ariza rad etildi.")
				_, _ = bot.Send(edit)
			}
		} else {
			log.Printf("[DRIVER REJECT ERR] %v", err)
			answer("Bazadagi xato")
		}

	case strings.HasPrefix(data, "ad:publish:"):
		answer("E'lon yuborilmoqda")
		publishAdvertisement(chatID, userID)

	default:
		log.Printf("[CALLBACK UNKNOWN] data=%q", data)
		answer("Noma'lum buyruq")
	}
}

func showPendingDrivers(chatID int64) {
	log.Printf("[PENDING DRIVERS] chat=%d", chatID)
	rows, err := models.DB.Query(`
		SELECT id, name, phone, car_model, car_number, COALESCE(photo_file_id, '')
		FROM bot_drivers WHERE status='pending'
		ORDER BY created DESC LIMIT 30
	`)
	if err != nil {
		log.Printf("[PENDING DRIVERS ERR] %v", err)
		send(chatID, "Bazadan ma'lumot olishda xato.", adminMenu())
		return
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		var id int64
		var name, phone, car, number, photoID string
		if rows.Scan(&id, &name, &phone, &car, &number, &photoID) != nil {
			continue
		}
		count++
		text := fmt.Sprintf(
			"🚖 <b>ARIZA #%d</b>\n"+
				"━━━━━━━━━━━━━━━━━━━━━━\n"+
				"👤 <b>Ism:</b> %s\n"+
				"📞 <b>Telefon:</b> <code>%s</code>\n"+
				"🚗 <b>Mashina:</b> %s\n"+
				"🔢 <b>Raqami:</b> <code>%s</code>\n"+
				"🆔 <b>ID:</b> <code>%d</code>",
			count, html(name), html(phone), html(car), html(number), id,
		)
		kb := tgbotapi.NewInlineKeyboardMarkup(
			tgbotapi.NewInlineKeyboardRow(
				tgbotapi.NewInlineKeyboardButtonData("✅ Tasdiqlash", fmt.Sprintf("driver:approve:%d", id)),
				tgbotapi.NewInlineKeyboardButtonData("❌ Rad etish", fmt.Sprintf("driver:reject:%d", id)),
			),
		)
		if photoID != "" {
			photo := tgbotapi.NewPhoto(chatID, tgbotapi.FileID(photoID))
			photo.Caption = text
			photo.ParseMode = "HTML"
			photo.ReplyMarkup = &kb
			_, _ = bot.Send(photo)
		} else {
			send(chatID, text, kb)
		}
	}
	if count == 0 {
		send(chatID, "📭 Kutilayotgan arizalar yo‘q.", adminMenu())
	}
}

func showDrivers(chatID int64) {
	log.Printf("[ALL DRIVERS] chat=%d", chatID)
	rows, err := models.DB.Query(`
		SELECT id, name, phone, car_model, car_number, status, COALESCE(photo_file_id, '')
		FROM bot_drivers ORDER BY created DESC LIMIT 30
	`)
	if err != nil {
		log.Printf("[ALL DRIVERS ERR] %v", err)
		send(chatID, "Xato.", adminMenu())
		return
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		var id int64
		var name, phone, car, number, status, photoID string
		if rows.Scan(&id, &name, &phone, &car, &number, &status, &photoID) != nil {
			continue
		}
		count++
		caption := fmt.Sprintf(
			"🚖 <b>%s</b>\n"+
				"━━━━━━━━━━━━━━━━━━━━━━\n"+
				"📞 <b>Telefon:</b> <code>%s</code>\n"+
				"🚗 <b>Mashina:</b> %s\n"+
				"🔢 <b>Raqami:</b> <code>%s</code>\n"+
				"📌 <b>Holati:</b> <b>%s</b>\n"+
				"🆔 <b>ID:</b> <code>%d</code>",
			html(name), html(phone), html(car), html(number), html(status), id,
		)
		if photoID != "" {
			photo := tgbotapi.NewPhoto(chatID, tgbotapi.FileID(photoID))
			photo.Caption = caption
			photo.ParseMode = "HTML"
			_, _ = bot.Send(photo)
		} else {
			send(chatID, caption, nil)
		}
	}
	if count == 0 {
		send(chatID, "📭 Haydovchilar ro‘yxati bo‘sh.", adminMenu())
	}
}

func showGroups(chatID int64) {
	log.Printf("[GROUPS] chat=%d", chatID)
	rows, err := models.DB.Query(`
		SELECT id, title, kind, username FROM bot_groups
		WHERE active=true ORDER BY created DESC
	`)
	if err != nil {
		log.Printf("[GROUPS ERR] %v", err)
		send(chatID, "Guruhlarni olishda xato.", adminMenu())
		return
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		var id int64
		var title, kind, username string
		if rows.Scan(&id, &title, &kind, &username) != nil {
			continue
		}
		count++

		unameText := "Yo‘q"
		if strings.TrimSpace(username) != "" {
			unameText = "@" + strings.TrimPrefix(strings.TrimSpace(username), "@")
		}

		icon := "👥"
		if kind == "channel" {
			icon = "📢"
		}

		cardText := fmt.Sprintf(
			"%s <b>%s</b>\n"+
				"━━━━━━━━━━━━━━━━━━━━━━\n"+
				"Turi: <code>%s</code>\n"+
				"Username: %s\n"+
				"ID: <code>%d</code>",
			icon, html(title), html(kind), html(unameText), id,
		)
		delKB := tgbotapi.NewInlineKeyboardMarkup(
			tgbotapi.NewInlineKeyboardRow(
				tgbotapi.NewInlineKeyboardButtonData("🗑 O‘chirish", fmt.Sprintf("group:del:%d", id)),
			),
		)
		send(chatID, cardText, delKB)
	}

	if count == 0 {
		send(chatID, "📭 Hozircha faol kanal yoki guruh yo‘q.", nil)
	}

	startAddGroupFlow(chatID, chatID)
}

func showStats(chatID int64) {
	log.Printf("[STATS] chat=%d", chatID)
	var users, drivers, groups int
	_ = models.DB.QueryRow("SELECT COUNT(*) FROM bot_users").Scan(&users)
	_ = models.DB.QueryRow("SELECT COUNT(*) FROM bot_drivers").Scan(&drivers)
	_ = models.DB.QueryRow("SELECT COUNT(*) FROM bot_groups WHERE active=true").Scan(&groups)

	send(chatID, fmt.Sprintf(
		"📊 <b>BOT STATISTIKASI</b>\n"+
			"━━━━━━━━━━━━━━━━━━━━━━\n"+
			"👥 <b>Foydalanuvchilar:</b> <code>%d</code>\n"+
			"🚖 <b>Haydovchilar:</b> <code>%d</code>\n"+
			"📡 <b>Faol kanallar:</b> <code>%d</code>\n"+
			"━━━━━━━━━━━━━━━━━━━━━━",
		users, drivers, groups,
	), adminMenu())
}

func handleAdvertisementText(m *tgbotapi.Message) bool {
	s := getSession(m.From.ID)

	if s.Step == "broadcast" && m.Text == "❌ Bekor qilish" {
		clearSession(m.From.ID)
		send(m.Chat.ID, "❌ Bekor qilindi.", adminMenu())
		return true
	}

	if strings.HasPrefix(s.Step, "ad_") && m.Text == "❌ Bekor qilish" {
		clearSession(m.From.ID)
		if isAdmin(m.From.ID) {
			send(m.Chat.ID, "❌ E'lon bekor qilindi.", adminMenu())
		} else {
			send(m.Chat.ID, "❌ E'lon bekor qilindi.", userMenu(m.From.ID))
		}
		return true
	}

	switch s.Step {
	case "ad_seats":
		log.Printf("[AD SEATS] user=%d text=%q", m.From.ID, m.Text)
		n, err := strconv.Atoi(strings.TrimSpace(m.Text))
		if err != nil || n < 1 || n > 4 {
			send(m.Chat.ID, "⚠️ 1 dan 4 gacha son kiriting:", nil)
			return true
		}
		s.Seats = n
		s.Step = "ad_time"
		send(m.Chat.ID, "🕒 <b>Jo‘nash vaqtini kiriting:</b>\n<i>Masalan: 20:30</i>", nil)
		return true

	case "ad_time":
		log.Printf("[AD TIME] user=%d text=%q", m.From.ID, m.Text)
		if strings.TrimSpace(m.Text) == "" {
			send(m.Chat.ID, "⚠️ Jo‘nash vaqtini kiriting:", nil)
			return true
		}
		s.Departure = strings.TrimSpace(m.Text)
		s.Step = "ad_phone"
		kb := tgbotapi.NewReplyKeyboard(
			tgbotapi.NewKeyboardButtonRow(
				tgbotapi.NewKeyboardButtonContact("📱 Raqamni yuborish"),
			),
			tgbotapi.NewKeyboardButtonRow(
				tgbotapi.NewKeyboardButton("❌ Bekor qilish"),
			),
		)
		kb.ResizeKeyboard = true
		send(m.Chat.ID, "📞 <b>Telefon raqamingizni yuboring:</b>", kb)
		return true

	case "ad_phone":
		log.Printf("[AD PHONE] user=%d text=%q contact=%v", m.From.ID, m.Text, m.Contact != nil)
		phone := strings.TrimSpace(m.Text)
		if m.Contact != nil {
			phone = m.Contact.PhoneNumber
		}
		if phone == "" {
			send(m.Chat.ID, "⚠️ Telefon raqamini yuboring:", nil)
			return true
		}
		s.Phone = phone
		s.Step = "ad_note"
		kb := tgbotapi.NewReplyKeyboard(
			tgbotapi.NewKeyboardButtonRow(
				tgbotapi.NewKeyboardButton("Yo‘q"),
				tgbotapi.NewKeyboardButton("❌ Bekor qilish"),
			),
		)
		kb.ResizeKeyboard = true
		send(m.Chat.ID, "✍️ <b>Qo‘shimcha izoh yozing</b>\nyoki «Yo‘q» tugmasini bosing:", kb)
		return true

	case "ad_note":
		log.Printf("[AD NOTE] user=%d text=%q", m.From.ID, m.Text)
		if m.Text != "Yo‘q" && strings.TrimSpace(m.Text) != "" {
			s.Note = strings.TrimSpace(m.Text)
		} else {
			s.Note = ""
		}
		s.Step = "ad_confirm"

		text := adText(m.From, s)
		kb := tgbotapi.NewInlineKeyboardMarkup(
			tgbotapi.NewInlineKeyboardRow(
				tgbotapi.NewInlineKeyboardButtonData("🚀 Barcha kanal/guruhlarga yuborish", "ad:publish:now"),
			),
			tgbotapi.NewInlineKeyboardRow(
				tgbotapi.NewInlineKeyboardButtonData("❌ Bekor qilish", "cancel"),
			),
		)
		send(m.Chat.ID, text+"\n\n<b>E'lonni barcha kanallarga yuboramizmi?</b>", kb)
		return true

	case "broadcast":
		log.Printf("[BROADCAST SEND] user=%d text=%q", m.From.ID, m.Text)
		clearSession(m.From.ID)
		broadcastMessage(m.Text)
		send(m.Chat.ID, "📨 Xabar yuborish yakunlandi.", adminMenu())
		return true
	}

	return false
}

func adText(user *tgbotapi.User, s *Session) string {
	driverName := s.Name
	if driverName == "" && user != nil {
		driverName = strings.TrimSpace(user.FirstName + " " + user.LastName)
	}
	if driverName == "" {
		driverName = "Haydovchi"
	}

	username := "Mavjud emas"
	if user != nil && user.UserName != "" {
		username = "@" + strings.TrimPrefix(user.UserName, "@")
	}

	text := "╔══════════════════════╗\n" +
		"  <b>Yo‘nalish:</b> " + html(s.Route) + "\n" +
		"╚══════════════════════╝\n\n" +
		fmt.Sprintf("<b>Bo‘sh joy: </b> %d kishi\n", s.Seats) +
		"<b>Jo‘nash vaqti: </b> <code>" + html(s.Departure) + "</code>\n" +
		"<b>Telefon: </b> <code>" + html(s.Phone) + "</code>\n" +
		"<b>Haydovchi: </b> " + html(driverName) + "\n" +
		"<b>Telegram: </b> " + html(username)

	if s.Note != "" {
		text += "\n\n📝 <b>Izoh:</b> <i>" + html(s.Note) + "</i>"
	}
	return text
}

func publishAdvertisement(chatID, userID int64) {
	s := getSession(userID)
	log.Printf("[AD PUBLISH] chat=%d user=%d step=%s", chatID, userID, s.Step)
	if s.Step != "ad_confirm" {
		send(chatID, "⚠️ E'lon ma'lumotlari topilmadi. Qaytadan boshlang.", userMenu(userID))
		return
	}

	var dbName, dbUsername string
	_ = models.DB.QueryRow(
		"SELECT COALESCE(name, ''), COALESCE(username, '') FROM bot_drivers WHERE id=$1", userID,
	).Scan(&dbName, &dbUsername)

	if dbName == "" || dbUsername == "" {
		var uName, uUsername string
		_ = models.DB.QueryRow(
			"SELECT COALESCE(name, ''), COALESCE(username, '') FROM bot_users WHERE id=$1", userID,
		).Scan(&uName, &uUsername)
		if dbName == "" {
			dbName = uName
		}
		if dbUsername == "" {
			dbUsername = uUsername
		}
	}

	if s.Name == "" {
		s.Name = dbName
	}
	cleanUsername := strings.TrimPrefix(strings.TrimSpace(dbUsername), "@")

	user := &tgbotapi.User{
		ID:        userID,
		FirstName: s.Name,
		UserName:  cleanUsername,
	}
	text := adText(user, s)

	rows, err := models.DB.Query(`
		SELECT id FROM bot_groups WHERE active=true
	`)
	if err != nil {
		log.Printf("[AD PUBLISH GROUPS ERR] %v", err)
		send(chatID, "Guruhlarni olishda xato.", userMenu(userID))
		return
	}
	defer rows.Close()

	sent, failed := 0, 0
	for rows.Next() {
		var groupID int64
		if rows.Scan(&groupID) != nil {
			continue
		}

		var rowsButtons [][]tgbotapi.InlineKeyboardButton

		// 1-qator: Telefon raqam (matn ko'rinishida aniq ko'rinadi + nusxalash oson)
		// Agar tugma ham kerak bo'lsa, username bo'lsa Bog'lanish tugmasi chiqadi:
		if cleanUsername != "" {
			rowsButtons = append(rowsButtons, tgbotapi.NewInlineKeyboardRow(
				tgbotapi.NewInlineKeyboardButtonURL("Telegram orqali bog‘lanish", "https://t.me/"+cleanUsername),
			))
		}
		if strings.TrimSpace(s.Phone) != "" {
			rowsButtons = append(rowsButtons, tgbotapi.NewInlineKeyboardRow(
				tgbotapi.NewInlineKeyboardButtonURL("📞 "+strings.TrimSpace(s.Phone), ""),
			))
		}

		var msg tgbotapi.MessageConfig
		msg = tgbotapi.NewMessage(groupID, text)
		msg.ParseMode = "HTML"
		if len(rowsButtons) > 0 {
			kb := tgbotapi.NewInlineKeyboardMarkup(rowsButtons...)
			msg.ReplyMarkup = kb
		}

		if _, err := bot.Send(msg); err != nil {
			log.Printf("[AD PUBLISH GROUP ERR] group=%d: %v", groupID, err)
			failed++
			continue
		}
		log.Printf("[AD PUBLISH GROUP OK] group=%d", groupID)
		sent++
	}
	_, _ = models.DB.Exec(`
		INSERT INTO bot_posts(driver_id, group_id, message_id, text, phone, route, created)
		VALUES($1,0,0,$2,$3,$4,NOW())
	`, userID, text, s.Phone, s.Route)

	clearSession(userID)
	resultText := fmt.Sprintf(
		"✅ <b>E'LON YUBORISH YAKUNLANDI!</b>\n"+
			"━━━━━━━━━━━━━━━━━━━━━━\n"+
			"📨 <b>Yuborildi:</b> <code>%d</code>\n"+
			"❌ <b>Xatolik:</b> <code>%d</code>",
		sent, failed,
	)
	if isAdmin(userID) {
		send(chatID, resultText, adminMenu())
	} else {
		send(chatID, resultText, userMenu(userID))
	}
}

func broadcastMessage(text string) {
	rows, err := models.DB.Query("SELECT id FROM bot_users")
	if err != nil {
		log.Printf("[BROADCAST ERR] %v", err)
		return
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		var id int64
		if rows.Scan(&id) != nil || isBlocked(id) {
			continue
		}
		msg := tgbotapi.NewMessage(id, text)
		if _, err := bot.Send(msg); err == nil {
			count++
		}
		time.Sleep(40 * time.Millisecond)
	}
	log.Printf("[BROADCAST DONE] yuborildi=%d", count)
}

func handleMessage(m *tgbotapi.Message) {
	if m == nil || m.From == nil {
		log.Println("[MSG SKIP] m yoki m.From nil")
		return
	}

	id := m.From.ID
	chatID := m.Chat.ID
	log.Printf("[MSG IN] msg_id=%d chat=%d user=%d (@%s) cmd=%q text=%q photo=%d contact=%v",
		m.MessageID, chatID, id, m.From.UserName, m.Command(), m.Text, len(m.Photo), m.Contact != nil)

	if isBlocked(id) && !isAdmin(id) {
		log.Printf("[MSG BLOCKED] user=%d bloklangan", id)
		send(chatID, "🚫 Siz botdan foydalanish huquqidan mahrum qilingansiz.", nil)
		return
	}

	if m.IsCommand() {
		log.Printf("[CMD] /%s args=%q user=%d", m.Command(), m.CommandArguments(), id)
		switch m.Command() {
		case "start":
			if models.DB != nil {
				_, err := models.DB.Exec(`
					INSERT INTO bot_users(id,name,username,joined)
					VALUES($1,$2,$3,NOW())
					ON CONFLICT(id) DO UPDATE SET name=$2,username=$3
				`, id, m.From.FirstName, m.From.UserName)
				if err != nil {
					log.Printf("[START DB ERR] user=%d: %v", id, err)
				} else {
					log.Printf("[START DB OK] user=%d bot_users yangilandi", id)
				}
			} else {
				log.Println("[START DB WARN] models.DB nil")
			}

			sendStart(chatID, id)
			return

		case "admin":
			if isAdmin(id) {
				send(chatID, "👑 <b>ASOSIY ADMIN PANELI</b>", adminMenu())
			} else {
				log.Printf("[ADMIN CMD DENIED] user=%d != admin=%d", id, adminID)
			}
			return

		case "block":
			if !isAdmin(id) {
				return
			}
			target, err := strconv.ParseInt(strings.TrimSpace(m.CommandArguments()), 10, 64)
			if err != nil {
				send(chatID, "/block TELEGRAM_ID", adminMenu())
				return
			}
			if err := blockUser(target); err != nil {
				send(chatID, "Bloklashda xato.", adminMenu())
			} else {
				send(chatID, "🚫 Foydalanuvchi bloklandi.", adminMenu())
				send(target, "🚫 Siz administrator tomonidan bloklandingiz.", nil)
			}
			return

		case "unblock":
			if !isAdmin(id) {
				return
			}
			target, err := strconv.ParseInt(strings.TrimSpace(m.CommandArguments()), 10, 64)
			if err != nil {
				send(chatID, "/unblock TELEGRAM_ID", adminMenu())
				return
			}
			_ = unblockUser(target)
			send(chatID, "✅ Blokdan chiqarildi.", adminMenu())
			return
		}
	}

	if handleDriverPhoto(m) {
		return
	}
	if handleDriverText(m) {
		return
	}
	if handleGroupFlowText(m) {
		return
	}
	if handleAdvertisementText(m) {
		return
	}

	switch m.Text {
	case "📢 E'lon joylash":
		if isAdmin(id) || isApprovedDriver(id) {
			startAdFlow(chatID, id)
		}

	case "📝 Ariza yuborish":
		if isApprovedDriver(id) {
			startAdFlow(chatID, id)
		} else {
			startDriver(chatID, id)
		}

	case "📋 Haydovchi arizalari":
		if isAdmin(id) {
			showPendingDrivers(chatID)
		}

	case "🚖 Haydovchilar":
		if isAdmin(id) {
			showDrivers(chatID)
		}

	case "📡 Kanallar/guruhlar":
		if isAdmin(id) {
			showGroups(chatID)
		}

	case "🚫 Bloklash":
		if isAdmin(id) {
			send(chatID,
				"🚫 <b>BLOKLASH BOSHQARUVI</b>\n"+
					"━━━━━━━━━━━━━━━━━━━━━━\n"+
					"Bloklash: <code>/block TELEGRAM_ID</code>\n"+
					"Chiqarish: <code>/unblock TELEGRAM_ID</code>",
				adminMenu(),
			)
		}

	case "📊 Statistika":
		if isAdmin(id) {
			showStats(chatID)
		}

	case "📨 Xabar yuborish":
		if isAdmin(id) {
			clearSession(id)
			s := getSession(id)
			s.Step = "broadcast"
			send(chatID, "📨 <b>XABAR YUBORISH</b>\n━━━━━━━━━━━━━━━━━━━━━━\nBarcha foydalanuvchilarga yuboriladigan xabarni yozing:", cancelReplyMenu())
		}

	case "📞 Aloqa":
		log.Printf("[MENU ALOQA] user=%d", id)
		send(chatID,
			"📞 <b>ALOQA</b>\n"+
				"━━━━━━━━━━━━━━━━━━━━━━\n"+
				"Taksi xizmati bilan bog‘lanish uchun administratorga murojaat qiling.",
			userMenu(id),
		)

	case "ℹ️ Ma'lumot":
		log.Printf("[MENU MALUMOT] user=%d", id)
		send(chatID,
			"ℹ️ <b>MA'LUMOT</b>\n"+
				"━━━━━━━━━━━━━━━━━━━━━━\n"+
				"🚕 <b>Farg‘ona — Beshariq taksi xizmati</b>\n\n"+
				"Haydovchi bo‘lish uchun ariza yuboring va tasdiqlangandan keyin barcha kanallar/guruhlarga e'lon bering.",
			userMenu(id),
		)

	default:
		log.Printf("[MSG UNHANDLED] user=%d text=%q", id, m.Text)
	}
}

func html(s string) string {
	r := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		`"`, "&quot;",
		"'", "&#39;",
	)
	return r.Replace(s)
}

func main() {
	log.Println("[1/6] 🚕 Farg‘ona Beshariq bot ishga tushmoqda...")

	if err := beego.LoadAppConfig("ini", "conf/app.conf"); err != nil {
		log.Printf("[CONF WARN] conf/app.conf yuklanmadi: %v (standart AppConfig ishlatiladi)", err)
	} else {
		log.Println("[CONF OK] conf/app.conf yuklandi")
	}

	botToken = getConfig("bot_token")
	adminStr := getConfig("admin_id")

	if botToken == "" {
		log.Fatal("[FATAL] bot_token app.conf ichida topilmadi")
	}
	log.Println("[2/6] bot_token o‘qildi")

	var err error
	adminID, err = strconv.ParseInt(adminStr, 10, 64)
	if err != nil || adminID <= 0 {
		log.Fatalf("[FATAL] admin_id app.conf ichida noto‘g‘ri (%q): %v", adminStr, err)
	}
	log.Printf("[3/6] admin_id o‘qildi: %d", adminID)

	host := getConfig("dev::db_host")
	name := getConfig("dev::db_name")
	port := getConfig("dev::db_port")
	user := getConfig("dev::db_user")
	pass := getConfig("dev::db_pass")

	if host == "" {
		host = getConfig("db_host")
		name = getConfig("db_name")
		port = getConfig("db_port")
		user = getConfig("db_user")
		pass = getConfig("db_pass")
	}

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, pass, name,
	)
	log.Printf("[4/6] PostgreSQL DSN tayyorlandi: host=%s port=%s db=%s user=%s", host, port, name, user)

	if err = models.Init(dsn); err != nil {
		log.Fatalf("[FATAL] PostgreSQL ulanish xatosi: %v", err)
	}
	if models.DB == nil {
		log.Fatal("[FATAL] models.Init dan keyin models.DB baribir nil")
	}
	log.Println("[DB OK] models.Init muvaffaqiyatli yakunlandi")

	_, err = models.DB.Exec(`
		ALTER TABLE bot_drivers
		ADD COLUMN IF NOT EXISTS photo_file_id TEXT;

		CREATE TABLE IF NOT EXISTS bot_blocks (
			user_id BIGINT PRIMARY KEY,
			created TIMESTAMP DEFAULT NOW()
		);
	`)
	if err != nil {
		log.Fatalf("[FATAL] Jadvallarni tayyorlashda xato: %v", err)
	}
	log.Println("[DB OK] Qo‘shimcha ustun va bot_blocks jadvali tayyor")

	bot, err = tgbotapi.NewBotAPI(botToken)
	if err != nil {
		log.Fatalf("[FATAL] Telegram bot ulanish xatosi: %v", err)
	}
	bot.Debug = false

	me, err := bot.GetMe()
	if err != nil {
		log.Fatalf("[FATAL] Bot ma'lumotini olish xatosi: %v", err)
	}
	log.Printf("[5/6] ✅ Bot ulandi: @%s (id=%d)", me.UserName, me.ID)

	if _, err := models.DB.Exec(`
		INSERT INTO bot_admins(id,name,role,created)
		VALUES($1,'Asosiy admin','owner',NOW())
		ON CONFLICT(id) DO NOTHING
	`, adminID); err != nil {
		log.Printf("[DB WARN] Adminni bazaga yozishda xato: %v", err)
	} else {
		log.Printf("[DB OK] Admin (%d) bot_admins jadvalida tekshirildi", adminID)
	}

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := bot.GetUpdatesChan(u)
	log.Println("[6/6] 🚀 Long polling boshlandi. Xabarlar kutilmoqda...")

	for update := range updates {
		log.Printf("[UPDATE] update_id=%d msg=%v cb=%v", update.UpdateID, update.Message != nil, update.CallbackQuery != nil)
		if update.CallbackQuery != nil {
			handleCallback(update.CallbackQuery)
		}

		if update.Message != nil {
			handleMessage(update.Message)
		}
	}
}
