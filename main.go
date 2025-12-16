package main

import (
    "database/sql"
    "fmt"
    "log"
    "strconv"
    "strings"
    tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

var db *sql.DB

// Admin user ID - CHANGE THIS to your Telegram user ID
const ADMIN_ID = 5918244402 // Replace with your actual ID

func main() {
    // Initialize database
    db = initDB()
    defer db.Close()

    // Initialize bot
    bot, err := tgbotapi.NewBotAPI("8436364169:AAFsNlGSwWIjnYhI40BAkp26dL_x3rZ8gFg")
    if err != nil {
        log.Panic(err)
    }

    bot.Debug = true
    log.Printf("Bot started: @%s", bot.Self.UserName)

    // Add some demo products if database is empty
    addDemoProducts()

    u := tgbotapi.NewUpdate(0)
    u.Timeout = 60

    updates := bot.GetUpdatesChan(u)

    for update := range updates {
        // Handle text messages
        if update.Message != nil {
            handleMessage(bot, update.Message)
        }

        // Handle button clicks
        if update.CallbackQuery != nil {
            handleCallback(bot, update.CallbackQuery)
        }
    }
}

func handleMessage(bot *tgbotapi.BotAPI, message *tgbotapi.Message) {
    userID := message.From.ID
    chatID := message.Chat.ID

    log.Printf("[%s] %s", message.From.UserName, message.Text)

    // Command handling
    switch {
    case message.Command() == "start":
        handleStart(bot, chatID)

    case message.Command() == "shop":
        handleShop(bot, chatID)

    case message.Command() == "cart":
        handleCart(bot, chatID, userID)

    case message.Command() == "addproduct":
        handleAddProductCommand(bot, chatID, userID, message.CommandArguments())

    case message.Command() == "help":
        handleHelp(bot, chatID)

    default:
        msg := tgbotapi.NewMessage(chatID, "I don't understand that command. Try /help")
        bot.Send(msg)
    }
}

func handleStart(bot *tgbotapi.BotAPI, chatID int64) {
    welcomeText := `🛍️ Welcome to ShopMaster Bot!

I'm your personal shopping assistant.

Available commands:
/shop - Browse products
/cart - View your cart
/help - Get help

Ready to shop? Try /shop!`

    msg := tgbotapi.NewMessage(chatID, welcomeText)
    bot.Send(msg)
}

func handleShop(bot *tgbotapi.BotAPI, chatID int64) {
    products, err := getAllProducts(db)
    if err != nil {
        msg := tgbotapi.NewMessage(chatID, "Error loading products. Please try again.")
        bot.Send(msg)
        return
    }

    if len(products) == 0 {
        msg := tgbotapi.NewMessage(chatID, "No products available right now. Check back later!")
        bot.Send(msg)
        return
    }

    msg := tgbotapi.NewMessage(chatID, "🛒 Available Products:")
    bot.Send(msg)

    for _, product := range products {
        productText := fmt.Sprintf("📦 *%s*\n\n%s\n\n💰 Price: $%.2f\n📊 In Stock: %d",
            product.Name, product.Description, product.Price, product.Stock)

        msg := tgbotapi.NewMessage(chatID, productText)
        msg.ParseMode = "Markdown"

        // Add "Add to Cart" button
        keyboard := tgbotapi.NewInlineKeyboardMarkup(
            tgbotapi.NewInlineKeyboardRow(
                tgbotapi.NewInlineKeyboardButtonData("🛒 Add to Cart", fmt.Sprintf("add_%d", product.ID)),
            ),
        )
        msg.ReplyMarkup = keyboard

        // Send product image if available
        if product.ImageURL != "" {
            photoMsg := tgbotapi.NewPhoto(chatID, tgbotapi.FileURL(product.ImageURL))
            photoMsg.Caption = productText
            photoMsg.ParseMode = "Markdown"
            photoMsg.ReplyMarkup = keyboard
            bot.Send(photoMsg)
        } else {
            bot.Send(msg)
        }
    }
}

func handleCart(bot *tgbotapi.BotAPI, chatID int64, userID int64) {
    query := `
    SELECT p.id, p.name, p.price, c.quantity 
    FROM cart c 
    JOIN products p ON c.product_id = p.id 
    WHERE c.user_id = ?`

    rows, err := db.Query(query, userID)
    if err != nil {
        msg := tgbotapi.NewMessage(chatID, "Error loading cart.")
        bot.Send(msg)
        return
    }
    defer rows.Close()

    var cartText strings.Builder
    cartText.WriteString("🛒 *Your Cart:*\n\n")

    var total float64
    itemCount := 0

    for rows.Next() {
        var id int
        var name string
        var price float64
        var quantity int

        rows.Scan(&id, &name, &price, &quantity)

        itemTotal := price * float64(quantity)
        total += itemTotal

        cartText.WriteString(fmt.Sprintf("• %s\n  Qty: %d × $%.2f = $%.2f\n\n",
            name, quantity, price, itemTotal))
        itemCount++
    }

    if itemCount == 0 {
        msg := tgbotapi.NewMessage(chatID, "Your cart is empty! Browse /shop to add items.")
        bot.Send(msg)
        return
    }

    cartText.WriteString(fmt.Sprintf("─────────────\n*Total: $%.2f*", total))

    msg := tgbotapi.NewMessage(chatID, cartText.String())
    msg.ParseMode = "Markdown"

    keyboard := tgbotapi.NewInlineKeyboardMarkup(
        tgbotapi.NewInlineKeyboardRow(
            tgbotapi.NewInlineKeyboardButtonData("✅ Checkout", "checkout"),
            tgbotapi.NewInlineKeyboardButtonData("🗑️ Clear Cart", "clear_cart"),
        ),
    )
    msg.ReplyMarkup = keyboard

    bot.Send(msg)
}

func handleCallback(bot *tgbotapi.BotAPI, callback *tgbotapi.CallbackQuery) {
    chatID := callback.Message.Chat.ID
    userID := callback.From.ID
    data := callback.Data

    // Acknowledge the callback
    bot.Request(tgbotapi.NewCallback(callback.ID, ""))

    switch {
    case strings.HasPrefix(data, "add_"):
        // Extract product ID
        productIDStr := strings.TrimPrefix(data, "add_")
        productID, _ := strconv.Atoi(productIDStr)

        // Add to cart
        query := `INSERT INTO cart (user_id, product_id, quantity) 
                  VALUES (?, ?, 1) 
                  ON CONFLICT(user_id, product_id) 
                  DO UPDATE SET quantity = quantity + 1`
        _, err := db.Exec(query, userID, productID)

        if err != nil {
            msg := tgbotapi.NewMessage(chatID, "Error adding to cart.")
            bot.Send(msg)
            return
        }

        msg := tgbotapi.NewMessage(chatID, "✅ Added to cart! View with /cart")
        bot.Send(msg)

    case data == "checkout":
        handleCheckout(bot, chatID, userID)

    case data == "clear_cart":
        db.Exec("DELETE FROM cart WHERE user_id = ?", userID)
        msg := tgbotapi.NewMessage(chatID, "🗑️ Cart cleared!")
        bot.Send(msg)
    }
}

func handleCheckout(bot *tgbotapi.BotAPI, chatID int64, userID int64) {
    // Calculate total
    query := `
    SELECT SUM(p.price * c.quantity) 
    FROM cart c 
    JOIN products p ON c.product_id = p.id 
    WHERE c.user_id = ?`

    var total float64
    db.QueryRow(query, userID).Scan(&total)

    if total == 0 {
        msg := tgbotapi.NewMessage(chatID, "Your cart is empty!")
        bot.Send(msg)
        return
    }

    // Save order
    db.Exec("INSERT INTO orders (user_id, total) VALUES (?, ?)", userID, total)

    // Clear cart
    db.Exec("DELETE FROM cart WHERE user_id = ?", userID)

    orderText := fmt.Sprintf("✅ *Order Confirmed!*\n\nTotal: $%.2f\n\nThank you for your purchase! 🎉", total)
    msg := tgbotapi.NewMessage(chatID, orderText)
    msg.ParseMode = "Markdown"
    bot.Send(msg)
}

func handleAddProductCommand(bot *tgbotapi.BotAPI, chatID int64, userID int64, args string) {
    // Check if user is admin
    if userID != ADMIN_ID {
        msg := tgbotapi.NewMessage(chatID, "❌ You don't have permission to add products.")
        bot.Send(msg)
        return
    }

    if args == "" {
        helpText := `📝 *Add Product Format:*

/addproduct Name | Description | Price | Stock | ImageURL

*Example:*
/addproduct iPhone 15 | Latest Apple smartphone | 999.99 | 10 | https://example.com/iphone.jpg

Leave ImageURL empty if no image.`

        msg := tgbotapi.NewMessage(chatID, helpText)
        msg.ParseMode = "Markdown"
        bot.Send(msg)
        return
    }

    // Parse arguments
    parts := strings.Split(args, "|")
    if len(parts) < 4 {
        msg := tgbotapi.NewMessage(chatID, "❌ Invalid format. Use: /addproduct Name | Desc | Price | Stock | ImageURL")
        bot.Send(msg)
        return
    }

    name := strings.TrimSpace(parts[0])
    description := strings.TrimSpace(parts[1])
    priceStr := strings.TrimSpace(parts[2])
    stockStr := strings.TrimSpace(parts[3])
    imageURL := ""
    if len(parts) > 4 {
        imageURL = strings.TrimSpace(parts[4])
    }

    price, err1 := strconv.ParseFloat(priceStr, 64)
    stock, err2 := strconv.Atoi(stockStr)

    if err1 != nil || err2 != nil {
        msg := tgbotapi.NewMessage(chatID, "❌ Invalid price or stock number.")
        bot.Send(msg)
        return
    }

    err := addProduct(db, name, description, imageURL, price, stock)
    if err != nil {
        msg := tgbotapi.NewMessage(chatID, "❌ Error adding product.")
        bot.Send(msg)
        return
    }

    msg := tgbotapi.NewMessage(chatID, fmt.Sprintf("✅ Product added: *%s*", name))
    msg.ParseMode = "Markdown"
    bot.Send(msg)
}

func handleHelp(bot *tgbotapi.BotAPI, chatID int64) {
    helpText := `🤖 *ShopMaster Bot - Help*

*Customer Commands:*
/start - Start the bot
/shop - Browse all products
/cart - View your shopping cart
/help - Show this help message

*Admin Commands:*
/addproduct - Add new product

Questions? Contact support!`

    msg := tgbotapi.NewMessage(chatID, helpText)
    msg.ParseMode = "Markdown"
    bot.Send(msg)
}

func addDemoProducts() {
    // Check if products exist
    var count int
    db.QueryRow("SELECT COUNT(*) FROM products").Scan(&count)

    if count == 0 {
        log.Println("Adding demo products...")
        addProduct(db, "Laptop", "High-performance laptop", "", 1299.99, 5)
        addProduct(db, "Wireless Mouse", "Ergonomic wireless mouse", "", 29.99, 20)
        addProduct(db, "USB-C Cable", "Fast charging cable", "", 12.99, 50)
        log.Println("Demo products added!")
    }
}