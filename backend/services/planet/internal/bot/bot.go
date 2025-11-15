package bot

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"log"
	"net/http"
	"planet/internal/service"
	"strconv"
	"strings"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
	maxbot "github.com/max-messenger/max-bot-api-client-go"
	"github.com/max-messenger/max-bot-api-client-go/schemes"
	_ "golang.org/x/image/webp"
)

const (
	msgAbout = `Чтобы помогать, не обязательно вкладывать деньги.

В **VK Planet** мы стремимся замедлить пластиковое загрязнение планеты, прививаем любовь к благотворительности и больше не платим за подписки на цифровые сервисы.

🌱 + 🤍

*VK Education и мессенджер MAX*`

	msgMenu = `Каждая сданная пластикаовая бутылка и алюминиевая банка поможет нашей планете в борьбе с загрязнением. 
	
Мы начислим баллы за материал, VK удвоит их - на доброе дело.
	
*А еще сможешь купить подписки на любимые цифровые сервисы совсем бесплатно.*
**Все в MiniApp**`

	msgScanQRPrompt = `♻️ *Сдать вторсырье*

📷 Отправь фото QR-кода с фандомата

Сфотографируй QR-код на экране автомата и отправь фото.

После проверки ростки 🌱 начислятся автоматически!`

	msgError = "❌ Произошла ошибка. Попробуйте позже."
	msgErrorQR = "❌ Не удалось обработать QR-код. Попробуйте еще раз."
	
	msgBalanceFormat    = `ID: *%s*

*Баланс* *%d* 🌱 / *%d* 🤍

Сдано **%d** бутылок и банок

#%d место из %d

**%d** пожертвовано в **%d** фондов`
	
	msgPointsAwardedFormat = `✅ *Баллы начислены!*

Сдано: *%d + %d* банок и бутылок

Начислено:
• Ростки 🌱: *+%d*
• Сердечки 🤍: *+%d*

_VK удвоил баллы для благотворительности!_`
)

type MaxBot struct {
	api               *maxbot.Api
	userService       *service.UserService
	qrService         *service.QRService
	ctx               context.Context
	processedMessages map[string]bool
	waitingForQR      map[int64]bool
}

func NewMaxBot(
	token string,
	userService *service.UserService,
	qrService *service.QRService,
) (*MaxBot, error) {
	api, err := maxbot.New(token)
	if err != nil {
		return nil, fmt.Errorf("failed to create MAX API client: %w", err)
	}

	return &MaxBot{
		api:               api,
		userService:       userService,
		qrService:         qrService,
		ctx:               context.Background(),
		processedMessages: make(map[string]bool),
		waitingForQR:      make(map[int64]bool),
	}, nil
}

func (b *MaxBot) Start(ctx context.Context) error {
	b.ctx = ctx

	info, err := b.api.Bots.GetBot(ctx)
	if err != nil {
		return fmt.Errorf("failed to get bot info: %w", err)
	}

	log.Printf("Bot started: %s (@%s)", info.Name, info.Username)

	for upd := range b.api.GetUpdates(ctx) {
		switch upd := upd.(type) {
		case *schemes.MessageCreatedUpdate:
			b.handleMessage(upd)
		case *schemes.MessageCallbackUpdate:
			b.handleCallback(upd)
		case *schemes.BotStartedUpdate:
			b.handleBotStarted(upd)
		}
	}

	return nil
}

func (b *MaxBot) handleBotStarted(upd *schemes.BotStartedUpdate) {
	startID := fmt.Sprintf("start_%d_%d", upd.User.UserId, upd.ChatId)
	
	if b.processedMessages[startID] {
		return
	}
	b.processedMessages[startID] = true
	
	chatID := upd.ChatId
	userID := strconv.FormatInt(upd.User.UserId, 10)
	
	_, err := b.userService.GetOrCreateUser(userID)
	if err != nil {
		b.sendMessage(chatID, msgError)
		return
	}
	
	b.sendAbout(chatID)
}

func (b *MaxBot) handleMessage(upd *schemes.MessageCreatedUpdate) {
	msg := upd.Message
	msgID := fmt.Sprintf("msg_%d_%d_%s", msg.Sender.UserId, msg.Timestamp, upd.GetText())
	
	if b.processedMessages[msgID] {
		return
	}
	b.processedMessages[msgID] = true
	
	chatID := msg.Recipient.ChatId
	userID := strconv.FormatInt(msg.Sender.UserId, 10)
	text := upd.GetText()

	switch upd.GetCommand() {
	case "/start":
		delete(b.waitingForQR, chatID)
		_, err := b.userService.GetOrCreateUser(userID)
		if err != nil {
			b.sendMessage(chatID, msgError)
			return
		}
		b.sendAbout(chatID)
		return
	case "/menu":
		delete(b.waitingForQR, chatID)
		b.sendMenu(chatID, userID)
		return
	}

	if b.waitingForQR[chatID] {
		if len(msg.Body.Attachments) > 0 {
			for _, att := range msg.Body.Attachments {
				if photoAtt, ok := att.(*schemes.PhotoAttachment); ok {
					if photoURL := photoAtt.Payload.Url; photoURL != "" {
						qrData, err := b.decodeQRFromImage(photoURL)
						if err != nil {
							b.sendMessage(chatID, msgErrorQR)
							return
						}
						b.processQRCode(chatID, userID, qrData)
						return
					}
				}
			}
		}
		b.sendMessage(chatID, msgErrorQR)
		return
	}

	if text == "Меню" {
		b.sendMenu(chatID, userID)
		return
	}
}

func (b *MaxBot) handleCallback(upd *schemes.MessageCallbackUpdate) {
	callbackID := fmt.Sprintf("callback_%d_%s_%d", upd.Message.Sender.UserId, upd.Callback.Payload, upd.Message.Timestamp)
	
	if b.processedMessages[callbackID] {
		return
	}
	b.processedMessages[callbackID] = true
	
	chatID := upd.Message.Recipient.ChatId
	userID := strconv.FormatInt(upd.Message.Sender.UserId, 10)
	callbackData := upd.Callback.Payload

	switch callbackData {
	case "about":
		b.sendAbout(chatID)
	case "my_balance":
		b.sendBalance(chatID, userID)
	case "scan_qr":
		b.sendScanQRPrompt(chatID)
	case "menu":
		delete(b.waitingForQR, chatID)
		b.sendMenu(chatID, userID)
	}

	b.api.Messages.AnswerOnCallback(b.ctx, upd.Callback.Payload, &schemes.CallbackAnswer{
		Notification: "✓",
	})
}

func (b *MaxBot) sendMenu(chatID int64, userID string) {
	keyboard := b.api.Messages.NewKeyboardBuilder()
	keyboard.AddRow().
		AddCallback("🌍 О нас", schemes.DEFAULT, "about")
	keyboard.AddRow().
		AddCallback("🌱 Моя статистика", schemes.DEFAULT, "my_balance").
		AddCallback("♻️ Сдать мусор", schemes.DEFAULT, "scan_qr")

	b.sendMessageWithKeyboardMarkdown(chatID, msgMenu, keyboard)
}

func (b *MaxBot) sendAbout(chatID int64) {
	keyboard := b.api.Messages.NewKeyboardBuilder()
	keyboard.AddRow().
		AddCallback("📃 Меню", schemes.DEFAULT, "menu")

	b.sendMessageWithKeyboardMarkdown(chatID, msgAbout, keyboard)
}

func (b *MaxBot) sendBalance(chatID int64, userID string) {
	profile, err := b.userService.GetExtendedUserProfile(userID)
	if err != nil {
		b.sendMessage(chatID, msgError)
		return
	}

	totalItems := profile.PlasticCount + profile.AluminiumCount

	text := fmt.Sprintf(msgBalanceFormat,
		profile.Identifier,
		profile.PersonalPoints,
		profile.CharityPoints,
		totalItems,
		profile.Rank.Rank,
		profile.Rank.TotalUsers,
		profile.DonationStats.TotalDonated,
		profile.DonationStats.FundsCount,
	)

	keyboard := b.api.Messages.NewKeyboardBuilder()
	keyboard.AddRow().
		AddCallback("📃 Меню", schemes.DEFAULT, "menu")

	b.sendMessageWithKeyboardMarkdown(chatID, text, keyboard)
}

func (b *MaxBot) sendScanQRPrompt(chatID int64) {
	keyboard := b.api.Messages.NewKeyboardBuilder()
	keyboard.AddRow().
		AddCallback("❌ Отмена", schemes.NEGATIVE, "menu")

	b.waitingForQR[chatID] = true
	b.sendMessageWithKeyboardMarkdown(chatID, msgScanQRPrompt, keyboard)
}

func (b *MaxBot) processQRCode(chatID int64, userID string, qrData string) {
	qrData = strings.TrimSpace(qrData)
	
	var qrCodeBase64 string
	var qrContent struct {
		SchemaVersion  int    `json:"schemaVersion"`
		SessionGuid    string `json:"sessionGuid"`
		MachineId      int    `json:"machineId"`
		PlasticCount   int64  `json:"plasticCount"`
		AluminiumCount int64  `json:"aluminiumCount"`
	}
	
	if strings.HasPrefix(qrData, "{") {
		if err := json.Unmarshal([]byte(qrData), &qrContent); err != nil {
			b.sendMessage(chatID, msgErrorQR)
			return
		}
		qrCodeBase64 = base64.StdEncoding.EncodeToString([]byte(qrData))
	} else {
		qrCodeBase64 = qrData
		decodedData, err := base64.StdEncoding.DecodeString(qrData)
		if err != nil {
			b.sendMessage(chatID, msgErrorQR)
			return
		}
		if err := json.Unmarshal(decodedData, &qrContent); err != nil {
			b.sendMessage(chatID, msgErrorQR)
			return
		}
	}
	
	if _, err := b.userService.GetOrCreateUser(userID); err != nil {
		b.sendMessage(chatID, msgError)
		return
	}
	
	result, err := b.qrService.ScanQR(userID, qrCodeBase64)
	if err != nil {
		b.sendMessage(chatID, fmt.Sprintf("❌ %s", err.Error()))
		return
	}
	
	b.sendPointsNotification(chatID, result.PersonalPointsAwarded, result.CharityPointsAwarded, qrContent.PlasticCount, qrContent.AluminiumCount)
	delete(b.waitingForQR, chatID)
}

func (b *MaxBot) sendPointsNotification(chatID int64, personalPoints, charityPoints, plastic, aluminium int64) {
	text := fmt.Sprintf(msgPointsAwardedFormat,
		plastic,
		aluminium,
		personalPoints,
		charityPoints,
	)
	
	keyboard := b.api.Messages.NewKeyboardBuilder()
	keyboard.AddRow().
		AddCallback("🌱 Мои баллы", schemes.DEFAULT, "my_balance").
		AddCallback("♻️ Сдать еще", schemes.DEFAULT, "scan_qr")
	keyboard.AddRow().
		AddCallback("📃 Меню", schemes.DEFAULT, "menu")
	
	b.sendMessageWithKeyboardMarkdown(chatID, text, keyboard)
}

func (b *MaxBot) decodeQRFromImage(imageURL string) (string, error) {
	resp, err := http.Get(imageURL)
	if err != nil {
		return "", fmt.Errorf("failed to download image: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to download image: status %d", resp.StatusCode)
	}
	
	img, _, err := image.Decode(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to decode image: %w", err)
	}
	
	bmp, err := gozxing.NewBinaryBitmapFromImage(img)
	if err != nil {
		return "", fmt.Errorf("failed to create bitmap: %w", err)
	}
	
	qrReader := qrcode.NewQRCodeReader()
	result, err := qrReader.Decode(bmp, nil)
	if err != nil {
		return "", fmt.Errorf("failed to decode QR code: %w", err)
	}
	
	return result.GetText(), nil
}

func (b *MaxBot) sendMessage(chatID int64, text string) {
	msg := maxbot.NewMessage().SetChat(chatID).SetText(text)
	_, err := b.api.Messages.Send(b.ctx, msg)
	if err != nil {
		log.Printf("Error sending message: %v", err)
	}
}

func (b *MaxBot) sendMessageWithKeyboard(chatID int64, text string, keyboard *maxbot.Keyboard) {
	msg := maxbot.NewMessage().SetChat(chatID).SetText(text).AddKeyboard(keyboard)
	_, err := b.api.Messages.Send(b.ctx, msg)
	if err != nil {
		log.Printf("Error sending message with keyboard (chatID=%d): %v", chatID, err)
	}
}

func (b *MaxBot) sendMessageWithKeyboardMarkdown(chatID int64, text string, keyboard *maxbot.Keyboard) {
	msg := maxbot.NewMessage().SetChat(chatID).SetText(text).SetFormat("markdown").AddKeyboard(keyboard)
	_, err := b.api.Messages.Send(b.ctx, msg)
	if err != nil {
		log.Printf("Error sending message with keyboard markdown (chatID=%d, text length=%d): %v", chatID, len(text), err)
	}
}
