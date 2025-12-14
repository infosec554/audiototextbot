package bot

import (
	"context"
	"fmt"
	"strings"
	"sync"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"audiototextbot/config"
	"audiototextbot/pkg/gotenberg"
	"audiototextbot/pkg/logger"
	"audiototextbot/pkg/openai"
	"audiototextbot/storage"
)

const (
	maxFileSizeBytes = 20 * 1024 * 1024
	maxWorkers       = 10
)

type Bot struct {
	api        *tgbotapi.BotAPI
	cfg        config.Config
	log        logger.ILogger
	storage    storage.IStorage
	whisper    *openai.WhisperClient
	gotenberg  *gotenberg.Client
	workerPool chan struct{}
}

func New(cfg config.Config, log logger.ILogger, stg storage.IStorage) (*Bot, error) {
	api, err := tgbotapi.NewBotAPI(cfg.TelegramBotToken)
	if err != nil {
		return nil, err
	}

	log.Info("Bot authorized", logger.String("username", api.Self.UserName))

	var whisperClient *openai.WhisperClient
	if cfg.OpenAIAPIKey != "" {
		whisperClient = openai.NewWhisperClient(cfg.OpenAIAPIKey)
		log.Info("Whisper API initialized")
	}

	gotenbergClient := gotenberg.NewClient(cfg.GotenbergURL)

	return &Bot{
		api:        api,
		cfg:        cfg,
		log:        log,
		storage:    stg,
		whisper:    whisperClient,
		gotenberg:  gotenbergClient,
		workerPool: make(chan struct{}, maxWorkers),
	}, nil
}

func (b *Bot) Start(ctx context.Context) {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := b.api.GetUpdatesChan(u)

	var wg sync.WaitGroup

	for {
		select {
		case <-ctx.Done():
			b.log.Info("Bot stopping...")
			wg.Wait()
			return
		case update := <-updates:
			b.workerPool <- struct{}{}
			wg.Add(1)
			go func(upd tgbotapi.Update) {
				defer wg.Done()
				defer func() { <-b.workerPool }()
				b.handleUpdate(ctx, upd)
			}(update)
		}
	}
}

func (b *Bot) handleUpdate(ctx context.Context, update tgbotapi.Update) {
	if update.Message != nil {
		if update.Message.SuccessfulPayment != nil {
			b.handleSuccessfulPayment(ctx, update.Message)
		} else {
			b.handleMessage(ctx, update.Message)
		}
	} else if update.CallbackQuery != nil {
		b.handleCallback(ctx, update.CallbackQuery)
	} else if update.PreCheckoutQuery != nil {
		b.handlePreCheckout(ctx, update.PreCheckoutQuery)
	}
}

func (b *Bot) handlePreCheckout(ctx context.Context, query *tgbotapi.PreCheckoutQuery) {
	pca := tgbotapi.PreCheckoutConfig{
		PreCheckoutQueryID: query.ID,
		OK:                 true,
	}
	b.api.Send(pca)
}

func (b *Bot) handleSuccessfulPayment(ctx context.Context, msg *tgbotapi.Message) {
	payment := msg.SuccessfulPayment
	payload := payment.InvoicePayload

	minutes := 0
	stars := payment.TotalAmount

	switch payload {
	case "invoice_start":
		if stars == 50 {
			minutes = 60
		}
	case "invoice_pro":
		if stars == 200 {
			minutes = 300 // 5 hours
		}
	case "invoice_business":
		if stars == 750 {
			minutes = 1200 // 20 hours
		}
	}

	if minutes > 0 {
		b.storage.User().AddPremiumTime(ctx, msg.From.ID, minutes)
		
		text := fmt.Sprintf("✅ <b>To'lov muvaffaqiyatli amalga oshirildi!</b>\n\n⏱️ Sizga <b>%d daqiqa</b> vaqt qo'shildi.", minutes)
		b.sendText(msg.Chat.ID, text)
		
		b.log.Info("Payment successful", 
			logger.Int("user_id", int(msg.From.ID)), 
			logger.Int("amount", stars),
			logger.String("payload", payload),
		)
	} else {
		b.sendText(msg.Chat.ID, "❌ To'lovda xatolik bo'ldi. Admin bilan bog'laning.")
		b.log.Error("Invalid payment payload or amount", 
			logger.String("payload", payload), 
			logger.Int("amount", stars),
		)
	}
}

func (b *Bot) handleMessage(ctx context.Context, msg *tgbotapi.Message) {
	if msg.From == nil {
		return
	}

	user := &storage.User{
		TelegramID:   msg.From.ID,
		Username:     msg.From.UserName,
		FirstName:    msg.From.FirstName,
		LastName:     msg.From.LastName,
		LanguageCode: msg.From.LanguageCode,
	}

	if err := b.storage.User().CreateOrUpdate(ctx, user); err != nil {
		b.log.Error("failed to save user", logger.Error(err))
	}

	b.storage.User().AddDailyBonus(ctx, user.TelegramID)

	if user.IsBlocked {
		b.sendText(msg.Chat.ID, "🚫 Siz bloklangansiz. Admin bilan bog'laning.")
		return
	}

	if msg.IsCommand() {
		b.handleCommand(ctx, msg, user)
		return
	}

	if msg.Text == "🎙️ Ovoz → Matn" || msg.Text == "📝 Matn → Ovoz" {
		b.sendText(msg.Chat.ID, "📤 Iltimos, ovozli xabar yoki matn yuboring!")
		return
	}

	if msg.Text == "👤 Hisobim" {
		b.cmdAccount(ctx, msg, user)
		return
	}
	
	if msg.Text == "💎 Premium" {
		b.cmdPremium(msg)
		return
	}

	if msg.Text == "⚙️ Sozlamalar" {
		b.cmdLanguage(msg)
		return
	}

	if !b.isSubscribed(msg.From.ID) {
		b.sendSubscribeMessage(msg.Chat.ID)
		return
	}

	updatedUser, _ := b.storage.User().GetByTelegramID(ctx, user.TelegramID)
	if updatedUser != nil {
		user = updatedUser
	}

	if msg.Voice != nil {
		if !b.checkTimeLimit(ctx, msg.Chat.ID, user) {
			return
		}
		b.handleVoice(ctx, msg, user)
		return
	}

	if msg.Audio != nil {
		if !b.checkTimeLimit(ctx, msg.Chat.ID, user) {
			return
		}
		b.handleAudio(ctx, msg, user)
		return
	}

	if msg.VideoNote != nil {
		if !b.checkTimeLimit(ctx, msg.Chat.ID, user) {
			return
		}
		b.handleVideoNote(ctx, msg, user)
		return
	}

	if msg.Document != nil {
		b.handleDocument(ctx, msg, user)
		return
	}

	if msg.Chat.Type == "private" && msg.Text != "" && !msg.IsCommand() {
		b.handleTextToAudio(ctx, msg, user)
		return
	}
}

func (b *Bot) checkTimeLimit(ctx context.Context, chatID int64, user *storage.User) bool {
	if user.Role == "admin" {
		return true
	}

	if user.RemainingSeconds <= 0 {
		b.sendNoTimeMessage(chatID, user)
		return false
	}

	return true
}

func (b *Bot) sendNoTimeMessage(chatID int64, user *storage.User) {
	text := fmt.Sprintf(`⚠️ <b>Vaqtingiz tugadi!</b>

💰 Qolgan vaqt: <b>0</b> minut
🪙 Coinlar: <b>%d</b> ta

━━━━━━━━━━━━━━━━━━

💡 <b>Vaqt olish uchun:</b>
• 💎 Premium paket sotib oling
• 🪙 Coinlar bilan vaqt oling (100 coin = 30 min)
• 📅 Har kuni active bo'ling (+2 min bonus)`, user.CoinBalance)

	keyboard := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("💎 Premium olish", "premium"),
			tgbotapi.NewInlineKeyboardButtonData("🪙 Coin bilan olish", "use_coins_time"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonURL("📩 Admin", "https://t.me/admin"),
		),
	)

	m := tgbotapi.NewMessage(chatID, text)
	m.ParseMode = "HTML"
	m.ReplyMarkup = keyboard
	b.api.Send(m)
}

func (b *Bot) isSubscribed(userID int64) bool {
	if b.cfg.RequiredChannelID == 0 {
		return true
	}

	member, err := b.api.GetChatMember(tgbotapi.GetChatMemberConfig{
		ChatConfigWithUser: tgbotapi.ChatConfigWithUser{
			ChatID: b.cfg.RequiredChannelID,
			UserID: userID,
		},
	})
	if err != nil {
		b.log.Error("failed to check subscription", logger.Error(err))
		return false
	}

	status := member.Status
	return status == "member" || status == "administrator" || status == "creator"
}

func (b *Bot) sendSubscribeMessage(chatID int64) {
	text := `🔒 <b>Botdan foydalanish uchun kanalga obuna bo'ling!</b>

Kanalga obuna bo'ling va "✅ Tekshirish" tugmasini bosing.`

	keyboard := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonURL("📢 Kanalga o'tish", "https://t.me/+your_channel_link"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("✅ Tekshirish", "check_subscription"),
		),
	)

	m := tgbotapi.NewMessage(chatID, text)
	m.ParseMode = "HTML"
	m.ReplyMarkup = keyboard
	b.api.Send(m)
}

func (b *Bot) checkLimits(ctx context.Context, chatID int64, user *storage.User, fileSize int) bool {
	limit := b.cfg.MaxFileSizeMB
	if user.IsPremium {
		limit = 50 
	}

	if fileSize > limit * 1024 * 1024 {
		b.sendText(chatID, fmt.Sprintf("📁 Fayl hajmi juda katta! Maksimal: %d MB", limit))
		return false
	}
	return true
}

func (b *Bot) handleCommand(ctx context.Context, msg *tgbotapi.Message, user *storage.User) {
	switch msg.Command() {
	case "start":
		b.cmdStart(msg, user)
	case "help":
		b.cmdHelp(msg)
	case "language", "lang":
		b.cmdLanguage(msg)
	case "account":
		b.cmdAccount(ctx, msg, user)
	case "premium":
		b.cmdPremium(msg)
	case "stars":
		b.cmdBuyStars(msg)
	case "admin":
		if user.Role == "admin" {
			b.cmdAdmin(msg)
		}
	case "stats":
		if user.Role == "admin" {
			b.cmdStats(ctx, msg)
		}
	case "addcoins":
		if user.Role == "admin" {
			b.cmdAddCoins(ctx, msg)
		}
	}
}

func (b *Bot) cmdAddCoins(ctx context.Context, msg *tgbotapi.Message) {
	args := strings.Fields(msg.CommandArguments())
	if len(args) < 2 {
		b.sendText(msg.Chat.ID, "❌ Format: /addcoins <telegram_id> <amount>")
		return
	}

	var targetID int64
	var amount int
	fmt.Sscanf(args[0], "%d", &targetID)
	fmt.Sscanf(args[1], "%d", &amount)

	if err := b.storage.User().AddCoins(ctx, targetID, amount); err != nil {
		b.sendText(msg.Chat.ID, "❌ Xatolik: "+err.Error())
		return
	}

	b.sendText(msg.Chat.ID, fmt.Sprintf("✅ %d coin qo'shildi. User: %d", amount, targetID))

	minutesToAdd := (amount / 100) * 30
	if minutesToAdd > 0 {
		b.storage.User().AddPremiumTime(ctx, targetID, minutesToAdd)
		b.sendText(msg.Chat.ID, fmt.Sprintf("⏱️ +%d minut vaqt qo'shildi", minutesToAdd))
	}
}

func (b *Bot) handleCallback(ctx context.Context, cb *tgbotapi.CallbackQuery) {
	callback := tgbotapi.NewCallback(cb.ID, "")
	b.api.Request(callback)

	user, err := b.storage.User().GetByTelegramID(ctx, cb.From.ID)
	if err != nil {
		b.log.Error("failed to get user", logger.Error(err))
		return
	}

	data := cb.Data

	switch {
	case data == "check_subscription":
		if b.isSubscribed(cb.From.ID) {
			b.sendText(cb.Message.Chat.ID, "✅ Obuna tasdiqlandi! Endi botdan foydalanishingiz mumkin.")
		} else {
			b.sendText(cb.Message.Chat.ID, "❌ Siz hali kanalga obuna bo'lmagansiz!")
		}

	case data == "home":
		msg := &tgbotapi.Message{
			Chat: cb.Message.Chat,
			From: cb.From,
		}
		b.cmdStart(msg, user)

	case data == "my_account":
		b.cmdAccount(ctx, cb.Message, user)
		
	case data == "premium":
		b.cmdPremium(cb.Message)
		
	case data == "invoice_start":
		b.sendInvoice(cb.Message.Chat.ID, "Start Paketi", "1 soat sifatli transkripsiya", "invoice_start", 50)
	
	case data == "invoice_pro":
		b.sendInvoice(cb.Message.Chat.ID, "Pro Paketi", "5 soat sifatli transkripsiya", "invoice_pro", 200)
		
	case data == "invoice_business":
		b.sendInvoice(cb.Message.Chat.ID, "Business Paketi", "20 soat sifatli transkripsiya", "invoice_business", 750)

	case data == "language":
		b.cmdLanguage(cb.Message)

	case data == "add_to_group":
		text := `➕ <b>Meni guruhga qo'shish</b>

1️⃣ Guruhingizni oching
2️⃣ «Guruh sozlamalari» → «A'zo qo'shish»
3️⃣ Meni qidiring va qo'shing

✨ Guruhda barcha ovozli xabarlarni avtomatik matnga aylantiraman!`
		b.sendText(cb.Message.Chat.ID, text)

	case data == "buy_stars":
		b.cmdBuyStars(cb.Message)

	case data == "use_coins_time":
		if user.CoinBalance >= 100 {
			if err := b.storage.User().UseCoins(ctx, cb.From.ID, 100); err == nil {
				b.storage.User().AddPremiumTime(ctx, cb.From.ID, 30)
				b.sendText(cb.Message.Chat.ID, "✅ 100 coin ishlatildi! +30 minut qo'shildi.")
			}
		} else {
			b.sendText(cb.Message.Chat.ID, fmt.Sprintf("❌ Yetarli coin yo'q! Sizda: %d coin (Kerak: 100)", user.CoinBalance))
		}

	case data == "use_stars":
		if user.Stars >= 10 {
			if err := b.storage.User().UseStars(ctx, cb.From.ID, 10); err == nil {
				b.sendText(cb.Message.Chat.ID, "✅ 10 yulduz ishlatildi! Endi 1 marta foydalanishingiz mumkin.")
			}
		} else {
			b.sendText(cb.Message.Chat.ID, "❌ Yetarli yulduz yo'q! (Kerak: 10 ⭐)")
		}

	case strings.HasPrefix(data, "lang_"):
		lang := strings.TrimPrefix(data, "lang_")
		if err := b.storage.User().SetLanguage(ctx, cb.From.ID, lang); err != nil {
			b.log.Error("failed to set language", logger.Error(err))
			b.sendText(cb.Message.Chat.ID, "❌ Xatolik yuz berdi")
			return
		}

		langName := languages[lang]
		text := fmt.Sprintf("✅ Til o'zgartirildi: %s", langName)
		b.sendText(cb.Message.Chat.ID, text)
	}
}

func (b *Bot) sendText(chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ParseMode = "HTML"
	b.api.Send(msg)
}
