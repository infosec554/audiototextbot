package bot

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"audiototextbot/pkg/gotenberg"
	"audiototextbot/pkg/logger"
	"audiototextbot/storage"
)

func (b *Bot) handleVoice(ctx context.Context, msg *tgbotapi.Message, user *storage.User) {
	b.sendText(msg.Chat.ID, "🎙️ Ovozli xabar qabul qilindi.\n⏳ Matnga aylantirilmoqda...")

	fileURL, err := b.api.GetFileDirectURL(msg.Voice.FileID)
	if err != nil {
		b.log.Error("failed to get voice file URL", logger.Error(err))
		b.sendText(msg.Chat.ID, "❌ Xatolik: fayl yuklab olinmadi")
		return
	}

	text, detectedLang, durationSec, err := b.transcribeAudio(fileURL)
	if err != nil {
		b.log.Error("failed to convert audio to text", logger.Error(err))
		b.sendText(msg.Chat.ID, "❌ Xatolik: audio matnga aylantirilmadi")
		return
	}

	b.storage.User().UpdateStreak(ctx, user.TelegramID)
	b.storage.User().UseTime(ctx, user.TelegramID, durationSec)

	updatedUser, _ := b.storage.User().GetByTelegramID(ctx, user.TelegramID)
	remainingMin := updatedUser.RemainingSeconds / 60
	remainingSec := updatedUser.RemainingSeconds % 60

	conv := &storage.Conversion{
		UserID:      user.ID,
		Type:        "audio_to_text",
		InputFileID: msg.Voice.FileID,
		OutputText:  text,
		Status:      "completed",
	}
	b.storage.Conversion().Create(ctx, conv)

	langEmoji := getLangEmoji(detectedLang)
	result := fmt.Sprintf(`✅ <b>Natija</b> %s

<i>%s</i>

━━━━━━━━━━━━━━━━━━
⏱️ Ishlatildi: <b>%d</b> soniya
💰 Qoldi: <b>%d:%02d</b> minut
🔥 Streak: <b>%d</b> kun`, langEmoji, text, durationSec, remainingMin, remainingSec, updatedUser.Streak)

	b.sendText(msg.Chat.ID, result)
}

func (b *Bot) handleAudio(ctx context.Context, msg *tgbotapi.Message, user *storage.User) {
	b.sendText(msg.Chat.ID, "🎵 Audio fayl qabul qilindi.\n⏳ Matnga aylantirilmoqda...")

	fileURL, err := b.api.GetFileDirectURL(msg.Audio.FileID)
	if err != nil {
		b.log.Error("failed to get audio file URL", logger.Error(err))
		b.sendText(msg.Chat.ID, "❌ Xatolik: fayl yuklab olinmadi")
		return
	}

	text, detectedLang, durationSec, err := b.transcribeAudio(fileURL)
	if err != nil {
		b.log.Error("failed to convert audio to text", logger.Error(err))
		b.sendText(msg.Chat.ID, "❌ Xatolik: audio matnga aylantirilmadi")
		return
	}

	b.storage.User().UpdateStreak(ctx, user.TelegramID)
	b.storage.User().UseTime(ctx, user.TelegramID, durationSec)

	updatedUser, _ := b.storage.User().GetByTelegramID(ctx, user.TelegramID)
	remainingMin := updatedUser.RemainingSeconds / 60
	remainingSec := updatedUser.RemainingSeconds % 60

	conv := &storage.Conversion{
		UserID:      user.ID,
		Type:        "audio_to_text",
		InputFileID: msg.Audio.FileID,
		OutputText:  text,
		Status:      "completed",
	}
	b.storage.Conversion().Create(ctx, conv)

	langEmoji := getLangEmoji(detectedLang)
	result := fmt.Sprintf(`✅ <b>Natija</b> %s

<i>%s</i>

━━━━━━━━━━━━━━━━━━
⏱️ Ishlatildi: <b>%d</b> soniya
💰 Qoldi: <b>%d:%02d</b> minut
🔥 Streak: <b>%d</b> kun`, langEmoji, text, durationSec, remainingMin, remainingSec, updatedUser.Streak)

	b.sendText(msg.Chat.ID, result)
}

func (b *Bot) handleVideoNote(ctx context.Context, msg *tgbotapi.Message, user *storage.User) {
	b.sendText(msg.Chat.ID, "🎬 Video doira qabul qilindi.\n⏳ Matnga aylantirilmoqda...")

	fileURL, err := b.api.GetFileDirectURL(msg.VideoNote.FileID)
	if err != nil {
		b.log.Error("failed to get video note file URL", logger.Error(err))
		b.sendText(msg.Chat.ID, "❌ Xatolik: fayl yuklab olinmadi")
		return
	}

	text, detectedLang, durationSec, err := b.transcribeAudio(fileURL)
	if err != nil {
		b.log.Error("failed to convert video note to text", logger.Error(err))
		b.sendText(msg.Chat.ID, "❌ Xatolik: video matnga aylantirilmadi")
		return
	}

	b.storage.User().UpdateStreak(ctx, user.TelegramID)
	b.storage.User().UseTime(ctx, user.TelegramID, durationSec)

	updatedUser, _ := b.storage.User().GetByTelegramID(ctx, user.TelegramID)
	remainingMin := updatedUser.RemainingSeconds / 60
	remainingSec := updatedUser.RemainingSeconds % 60

	conv := &storage.Conversion{
		UserID:      user.ID,
		Type:        "audio_to_text",
		InputFileID: msg.VideoNote.FileID,
		OutputText:  text,
		Status:      "completed",
	}
	b.storage.Conversion().Create(ctx, conv)

	langEmoji := getLangEmoji(detectedLang)
	result := fmt.Sprintf(`✅ <b>Natija</b> %s

<i>%s</i>

━━━━━━━━━━━━━━━━━━
⏱️ Ishlatildi: <b>%d</b> soniya
💰 Qoldi: <b>%d:%02d</b> minut
🔥 Streak: <b>%d</b> kun`, langEmoji, text, durationSec, remainingMin, remainingSec, updatedUser.Streak)

	b.sendText(msg.Chat.ID, result)
}

func (b *Bot) handleDocument(ctx context.Context, msg *tgbotapi.Message, user *storage.User) {
	fileName := msg.Document.FileName
	
	if !gotenberg.IsSupportedDocument(fileName) {
		b.sendText(msg.Chat.ID, "❌ Bu format qo'llab-quvvatlanmaydi!\n\n✅ Ruxsat berilgan formatlar:\n📄 TXT, DOC, DOCX, PDF, ODT")
		return
	}

	b.sendText(msg.Chat.ID, "📄 Hujjat qabul qilindi.\n⏳ Matn ajratilmoqda...")

	fileURL, err := b.api.GetFileDirectURL(msg.Document.FileID)
	if err != nil {
		b.log.Error("failed to get document URL", logger.Error(err))
		b.sendText(msg.Chat.ID, "❌ Xatolik: fayl yuklab olinmadi")
		return
	}

	tmpFile, err := b.downloadFile(fileURL, fileName)
	if err != nil {
		b.log.Error("failed to download document", logger.Error(err))
		b.sendText(msg.Chat.ID, "❌ Xatolik: fayl yuklab olinmadi")
		return
	}
	defer os.Remove(tmpFile)

	text, err := b.gotenberg.ExtractText(tmpFile)
	if err != nil {
		b.log.Error("failed to extract text", logger.Error(err))
		b.sendText(msg.Chat.ID, "❌ Xatolik: matn ajratib olinmadi")
		return
	}

	if len(text) > 4000 {
		text = text[:4000] + "...\n\n<i>(Matn qisqartirildi)</i>"
	}

	b.sendText(msg.Chat.ID, "📄 Matn ajratildi.\n⏳ Audioga aylantirilmoqda...")

	audioPath, err := b.textToAudio(text)
	if err != nil {
		b.log.Error("failed to convert to audio", logger.Error(err))
		b.sendText(msg.Chat.ID, "❌ Xatolik: matn audioga aylantirilmadi")
		return
	}
	defer os.Remove(audioPath)

	b.storage.User().UpdateStreak(ctx, user.TelegramID)

	audio := tgbotapi.NewAudio(msg.Chat.ID, tgbotapi.FilePath(audioPath))
	audio.Title = "📄 " + fileName
	audio.Caption = "✅ Hujjat audioga aylantirildi!"
	b.api.Send(audio)

	conv := &storage.Conversion{
		UserID:   user.ID,
		Type:     "document_to_audio",
		InputText: text[:min(500, len(text))],
		Status:   "completed",
	}
	b.storage.Conversion().Create(ctx, conv)
}

func (b *Bot) handleTextToAudio(ctx context.Context, msg *tgbotapi.Message, user *storage.User) {
	if len(msg.Text) < 2 {
		return
	}

	b.sendText(msg.Chat.ID, "📝 Matn qabul qilindi.\n⏳ Audioga aylantirilmoqda...")

	audioPath, err := b.textToAudio(msg.Text)
	if err != nil {
		b.log.Error("failed to convert text to audio", logger.Error(err))
		b.sendText(msg.Chat.ID, "❌ Xatolik: matn audioga aylantirilmadi")
		return
	}
	defer os.Remove(audioPath)

	b.storage.User().UpdateStreak(ctx, user.TelegramID)

	audio := tgbotapi.NewAudio(msg.Chat.ID, tgbotapi.FilePath(audioPath))
	audio.Title = "🔊 Text to Speech"
	audio.Caption = "✅ Tayyor!"
	sentMsg, err := b.api.Send(audio)
	if err != nil {
		b.log.Error("failed to send audio", logger.Error(err))
		b.sendText(msg.Chat.ID, "❌ Xatolik: audio yuborilmadi")
		return
	}

	var fileID string
	if sentMsg.Audio != nil {
		fileID = sentMsg.Audio.FileID
	}

	conv := &storage.Conversion{
		UserID:       user.ID,
		Type:         "text_to_audio",
		InputText:    msg.Text,
		OutputFileID: fileID,
		Status:       "completed",
	}
	b.storage.Conversion().Create(ctx, conv)
}

func (b *Bot) transcribeAudio(fileURL string) (text string, detectedLang string, durationSec int, err error) {
	if b.whisper == nil {
		return "⚠️ Whisper API sozlanmagan. OPENAI_API_KEY ni .env faylga qo'shing.", "", 0, nil
	}

	result, err := b.whisper.TranscribeFromURL(fileURL)
	if err != nil {
		return "", "", 0, err
	}

	return result.Text, result.DetectedLang, result.DurationSeconds, nil
}

func (b *Bot) downloadFile(fileURL, fileName string) (string, error) {
	resp, err := http.Get(fileURL)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	ext := filepath.Ext(fileName)
	tmpFile, err := os.CreateTemp("", "doc_*"+ext)
	if err != nil {
		return "", err
	}

	if _, err := io.Copy(tmpFile, resp.Body); err != nil {
		return "", err
	}
	tmpFile.Close()

	return tmpFile.Name(), nil
}

func getLangEmoji(lang string) string {
	langEmojis := map[string]string{
		"uz":      "🇺🇿",
		"ru":      "🇷🇺",
		"en":      "🇬🇧",
		"zh":      "🇨🇳",
		"chinese": "🇨🇳",
		"ja":      "🇯🇵",
		"ko":      "🇰🇷",
		"ar":      "🇸🇦",
		"tr":      "🇹🇷",
		"hi":      "🇮🇳",
		"de":      "🇩🇪",
		"fr":      "🇫🇷",
		"es":      "🇪🇸",
		"it":      "🇮🇹",
		"pt":      "🇵🇹",
	}

	if emoji, ok := langEmojis[lang]; ok {
		return emoji
	}
	return "🌍"
}

func (b *Bot) textToAudio(text string) (string, error) {
	tmpFile := filepath.Join(os.TempDir(), "tts_output.wav")

	cmd := exec.Command("espeak", "-v", "en", "-w", tmpFile, text)
	if err := cmd.Run(); err != nil {
		cmd = exec.Command("pico2wave", "-w", tmpFile, text)
		if err := cmd.Run(); err != nil {
			return "", fmt.Errorf("TTS engine not available: %w", err)
		}
	}

	return tmpFile, nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
