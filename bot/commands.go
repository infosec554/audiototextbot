package bot

import (
	"context"
	"fmt"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"audiototextbot/storage"
)

var languages = map[string]string{
	"uz": "🇺🇿 O'zbekcha",
	"ru": "🇷🇺 Русский",
	"en": "🇬🇧 English",
}

func getMainKeyboard() tgbotapi.ReplyKeyboardMarkup {
	return tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("🎙️ Ovoz → Matn"),
			tgbotapi.NewKeyboardButton("📝 Matn → Ovoz"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("👤 Hisobim"),
			tgbotapi.NewKeyboardButton("💎 Premium"),
		),
	)
}

func (b *Bot) cmdStart(msg *tgbotapi.Message, user *storage.User) {
	langName := languages[user.LanguageCode]
	if langName == "" {
		langName = "🇺🇿 O'zbekcha"
	}

	streakEmoji := "🔥"
	if user.Streak >= 7 {
		streakEmoji = "🏆"
	} else if user.Streak >= 3 {
		streakEmoji = "⚡"
	}

	text := fmt.Sprintf(`👋 <b>Assalomu alaykum, %s!</b>

🎙️ Menga <b>ovozli xabar</b> yuboring — matnga aylantirib beraman!

✨ <b>Imkoniyatlarim:</b>
• 🎤 Ovozli xabar → Matn
• 🎬 Video doira → Matn  
• 🎵 Audio fayl → Matn
• 📝 Matn → Ovoz

%s <b>Streak:</b> %d kun
⭐ <b>Yulduzlar:</b> %d ta
🌍 <b>Til:</b> %s

<i>Ovozli xabar yuboring yoki tugmalardan foydalaning!</i>`, user.FirstName, streakEmoji, user.Streak, user.Stars, langName)

	keyboard := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("👤 Hisobim", "my_account"),
			tgbotapi.NewInlineKeyboardButtonData("💎 Premium", "premium"),
			tgbotapi.NewInlineKeyboardButtonData("⭐ Yulduzlar", "buy_stars"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("➕ Guruhga qo'shish", "add_to_group"),
			tgbotapi.NewInlineKeyboardButtonData("🌍 Til", "language"),
		),
	)

	m := tgbotapi.NewMessage(msg.Chat.ID, text)
	m.ParseMode = "HTML"
	m.ReplyMarkup = keyboard
	b.api.Send(m)

	replyMsg := tgbotapi.NewMessage(msg.Chat.ID, "⬇️ Quyidagi tugmalardan foydalaning:")
	replyMsg.ReplyMarkup = getMainKeyboard()
	b.api.Send(replyMsg)
}

func (b *Bot) cmdHelp(msg *tgbotapi.Message) {
	text := `📚 <b>Foydalanish qo'llanmasi</b>

🎤 <b>Ovozli xabar → Matn:</b>
Ovozli xabar yuboring, men uni tezda matnga aylantiraman.

🎬 <b>Video doira → Matn:</b>
Telegram video notes yuboring, nutqni matnga aylantiraman.

🎵 <b>Audio fayl → Matn:</b>
Audio fayl yuboring, ichidagi nutqni matnga aylantiraman.

📝 <b>Matn → Ovoz:</b>
Matn yozing, men uni audio qilib beraman.

━━━━━━━━━━━━━━━━━━

⌨️ <b>Buyruqlar:</b>
/start — Botni boshlash
/help — Yordam
/language — Tilni o'zgartirish
/account — Mening hisobim
/premium — Premium paketlar
/stars — Yulduz sotib olish`

	keyboard := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("🏠 Bosh sahifa", "home"),
		),
	)

	m := tgbotapi.NewMessage(msg.Chat.ID, text)
	m.ParseMode = "HTML"
	m.ReplyMarkup = keyboard
	b.api.Send(m)
}

func (b *Bot) cmdLanguage(msg *tgbotapi.Message) {
	text := "🌍 <b>Tilni tanlang:</b>"

	keyboard := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("🇺🇿 O'zbekcha", "lang_uz"),
			tgbotapi.NewInlineKeyboardButtonData("🇷🇺 Русский", "lang_ru"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("🇬🇧 English", "lang_en"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("◀️ Orqaga", "home"),
		),
	)

	m := tgbotapi.NewMessage(msg.Chat.ID, text)
	m.ParseMode = "HTML"
	m.ReplyMarkup = keyboard
	b.api.Send(m)
}

func (b *Bot) cmdAccount(ctx context.Context, msg *tgbotapi.Message, user *storage.User) {
	conversions, _ := b.storage.Conversion().GetByUserID(ctx, user.ID)

	audioToText := 0
	textToAudio := 0
	for _, c := range conversions {
		if c.Type == "audio_to_text" {
			audioToText++
		} else if c.Type == "text_to_audio" {
			textToAudio++
		}
	}

	langName := languages[user.LanguageCode]
	if langName == "" {
		langName = "🇺🇿 O'zbekcha"
	}

	streakEmoji := "🔥"
	if user.Streak >= 7 {
		streakEmoji = "🏆"
	} else if user.Streak >= 3 {
		streakEmoji = "⚡"
	}

	premiumBadge := ""
	if user.IsPremium {
		premiumBadge = " 💎"
	}

	remainingMin := user.RemainingSeconds / 60
	remainingSec := user.RemainingSeconds % 60

	text := fmt.Sprintf(`👤 <b>Mening hisobim</b>%s

━━━━━━━━━━━━━━━━━━

🆔 <b>ID:</b> <code>%d</code>
👋 <b>Ism:</b> %s
🌍 <b>Til:</b> %s

━━━━━━━━━━━━━━━━━━

⏳ <b>Qolgan vaqt:</b> %d:%02d minut
💰 <b>Coinlar:</b> %d ta

━━━━━━━━━━━━━━━━━━

%s <b>Streak:</b> %d kun (Rekord: %d)
⭐ <b>Yulduzlar:</b> %d ta`, premiumBadge, msg.From.ID, user.FirstName, langName, remainingMin, remainingSec, user.CoinBalance, streakEmoji, user.Streak, user.MaxStreak, user.Stars)

	keyboard := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("💎 Premium olish", "premium"),
			tgbotapi.NewInlineKeyboardButtonData("⭐ Yulduz olish", "buy_stars"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("🌍 Til", "language"),
			tgbotapi.NewInlineKeyboardButtonData("🏠 Bosh sahifa", "home"),
		),
	)

	m := tgbotapi.NewMessage(msg.Chat.ID, text)
	m.ParseMode = "HTML"
	m.ReplyMarkup = keyboard
	b.api.Send(m)
}

func (b *Bot) cmdPremium(msg *tgbotapi.Message) {
	text := `💎 <b>Premium Paketlar (Telegram Stars)</b>

Sifatli transkripsiya va server xarajatlarini qoplash uchun:

📦 <b>Start — 1 soat</b>
⭐ 50 Yulduz

📦 <b>Pro — 5 soat</b>
⭐ 200 Yulduz (🔥 Tavsiya)

📦 <b>Business — 20 soat</b>
⭐ 750 Yulduz

<i>To'lov Telegram Stars (Yulduzlar) orqali amalga oshiriladi.</i>`

	keyboard := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("📦 Start (1 soat) - 50 ⭐", "invoice_start"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("📦 Pro (5 soat) - 200 ⭐", "invoice_pro"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("📦 Business (20 soat) - 750 ⭐", "invoice_business"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("🏠 Bosh sahifa", "home"),
		),
	)

	m := tgbotapi.NewMessage(msg.Chat.ID, text)
	m.ParseMode = "HTML"
	m.ReplyMarkup = keyboard
	b.api.Send(m)
}

func (b *Bot) sendInvoice(chatID int64, title, description, payload string, stars int) {
	invoice := tgbotapi.NewInvoice(
		chatID,
		title,
		description,
		payload,
		"", // Provider token is empty for Telegram Stars
		"XTR", // StartParameter - empty for internal usage
		"XTR", // Currency
		[]tgbotapi.LabeledPrice{
			{Label: "Narx", Amount: stars},
		},
	)
	b.api.Send(invoice)
}

func (b *Bot) cmdAdmin(msg *tgbotapi.Message) {
	text := `🔐 <b>Admin panel</b>

━━━━━━━━━━━━━━━━━━

📊 /stats — Statistika
👥 /users — Foydalanuvchilar
📢 /broadcast — Xabar yuborish`

	keyboard := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("📊 Statistika", "admin_stats"),
		),
	)

	m := tgbotapi.NewMessage(msg.Chat.ID, text)
	m.ParseMode = "HTML"
	m.ReplyMarkup = keyboard
	b.api.Send(m)
}

func (b *Bot) cmdStats(ctx context.Context, msg *tgbotapi.Message) {
	users, err := b.storage.User().GetAllUsers(ctx)
	if err != nil {
		b.sendText(msg.Chat.ID, "❌ Xatolik yuz berdi")
		return
	}

	totalConversions := 0
	activeToday := 0
	premiumCount := 0
	for _, u := range users {
		totalConversions += u.TotalConversions
		if u.IsPremium {
			premiumCount++
		}
	}

	text := fmt.Sprintf(`📊 <b>Bot statistikasi</b>

━━━━━━━━━━━━━━━━━━

👥 <b>Foydalanuvchilar:</b> %d ta
💎 <b>Premium:</b> %d ta
📈 <b>Jami konversiyalar:</b> %d ta
📅 <b>Bugun faol:</b> %d ta`, len(users), premiumCount, totalConversions, activeToday)

	b.sendText(msg.Chat.ID, text)
}

func (b *Bot) cmdBuyStars(msg *tgbotapi.Message) {
	text := `⭐ <b>Yulduzlar do'koni</b>

━━━━━━━━━━━━━━━━━━

Yulduzlar orqali kunlik limitdan ko'proq foydalaning!

💡 <b>10 yulduz = 1 konversiya</b>

━━━━━━━━━━━━━━━━━━

📦 <b>Paketlar:</b>
• 50 ⭐ — 10,000 so'm
• 100 ⭐ — 18,000 so'm
• 250 ⭐ — 40,000 so'm

━━━━━━━━━━━━━━━━━━

💳 Sotib olish uchun admin bilan bog'laning.`

	keyboard := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonURL("📩 Admin", "https://t.me/admin"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("🏠 Bosh sahifa", "home"),
		),
	)

	m := tgbotapi.NewMessage(msg.Chat.ID, text)
	m.ParseMode = "HTML"
	m.ReplyMarkup = keyboard
	b.api.Send(m)
}
