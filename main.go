package main

import (
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB
var templates *template.Template

// Session store (insecure - in-memory, predictable)
var sessions = make(map[string]*User)

type User struct {
	ID       int
	Username string
	Password string
	Email    string
	FullName string
	Bio      string
	IsAdmin  bool
	Balance  float64
	Avatar   string
}

type Product struct {
	ID          int
	Name        string
	Description string
	Price       float64
	ImageURL    string
	Stock       int
	Category    string
}

type Order struct {
	ID        int
	UserID    int
	ProductID int
	Quantity  int
	Total     float64
	Status    string
	CreatedAt string
}

type Message struct {
	ID         int
	FromUserID int
	ToUserID   int
	Content    string
	CreatedAt  string
	FromUser   string
}

type Comment struct {
	ID        int
	ProductID int
	UserID    int
	Content   string
	CreatedAt string
	Username  string
}

func main() {
	initDB()
	loadTemplates()

	// Static files
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	// Serve uploaded files
	http.Handle("/uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir("uploads"))))

	// Public routes
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/login", loginHandler)
	http.HandleFunc("/register", registerHandler)
	http.HandleFunc("/logout", logoutHandler)
	http.HandleFunc("/products", productsHandler)
	http.HandleFunc("/product/", productDetailHandler)
	http.HandleFunc("/search", searchHandler)
	http.HandleFunc("/api/product", apiProductHandler)

	// User routes
	http.HandleFunc("/dashboard", authMiddleware(dashboardHandler))
	http.HandleFunc("/profile", authMiddleware(profileHandler))
	http.HandleFunc("/profile/edit", authMiddleware(profileEditHandler))
	http.HandleFunc("/messages", authMiddleware(messagesHandler))
	http.HandleFunc("/message/send", authMiddleware(sendMessageHandler))
	http.HandleFunc("/orders", authMiddleware(ordersHandler))
	http.HandleFunc("/order/create", authMiddleware(createOrderHandler))
	http.HandleFunc("/settings", authMiddleware(settingsHandler))
	http.HandleFunc("/export", authMiddleware(exportHandler))
	http.HandleFunc("/transfer", authMiddleware(transferHandler))
	http.HandleFunc("/upload-avatar", authMiddleware(uploadAvatarHandler))

	// Admin routes
	http.HandleFunc("/admin", authMiddleware(adminHandler))
	http.HandleFunc("/admin/users", authMiddleware(adminUsersHandler))
	http.HandleFunc("/admin/backup", authMiddleware(adminBackupHandler))
	http.HandleFunc("/admin/ping", authMiddleware(adminPingHandler))
	http.HandleFunc("/admin/fetch", authMiddleware(adminFetchHandler))

	// API endpoints
	http.HandleFunc("/api/user/", apiUserHandler)
	http.HandleFunc("/api/messages", authMiddleware(apiMessagesHandler))

	log.Fatal(http.ListenAndServe(":8080", nil))
}

func initDB() {
	var err error
	db, err = sql.Open("sqlite3", "./gophermart.db")
	if err != nil {
		log.Fatal(err)
	}

	// Create tables
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			username TEXT UNIQUE NOT NULL,
			password TEXT NOT NULL,
			email TEXT,
			full_name TEXT,
			bio TEXT DEFAULT '',
			is_admin INTEGER DEFAULT 0,
			balance REAL DEFAULT 100.00,
			avatar TEXT DEFAULT '/static/img/default-avatar.png',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);
		
		CREATE TABLE IF NOT EXISTS products (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			description TEXT,
			price REAL,
			image_url TEXT,
			stock INTEGER DEFAULT 10,
			category TEXT
		);

		CREATE TABLE IF NOT EXISTS orders (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER,
			product_id INTEGER,
			quantity INTEGER,
			total REAL,
			status TEXT DEFAULT 'pending',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);

		CREATE TABLE IF NOT EXISTS messages (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			from_user_id INTEGER,
			to_user_id INTEGER,
			content TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);

		CREATE TABLE IF NOT EXISTS comments (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			product_id INTEGER,
			user_id INTEGER,
			content TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);

		CREATE TABLE IF NOT EXISTS admin_notes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			note TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);
	`)
	if err != nil {
		log.Fatal(err)
	}

	// Seed data
	db.Exec(`INSERT OR IGNORE INTO users (id, username, password, email, full_name, bio, is_admin, balance) VALUES 
		(1, 'admin', 'supersecretpassword', 'admin@gophermart.local', 'System Administrator', 'Platform administrator. Flag: FLAG{4dm1n_4cc0unt_c0mpr0m1s3d}', 1, 99999.00),
		(2, 'john_doe', 'password123', 'john@example.com', 'John Doe', 'Just a regular user who loves shopping!', 0, 500.00),
		(3, 'jane_smith', 'jane2024', 'jane@example.com', 'Jane Smith', 'Tech enthusiast and early adopter', 0, 750.00),
		(4, 'bob_wilson', 'bobsecure', 'bob@example.com', 'Bob Wilson', 'Collector of vintage items', 0, 250.00),
		(5, 'support', 'helpdesk99', 'support@gophermart.local', 'Customer Support', 'Here to help! Internal note: backup codes in /var/backups', 0, 0.00)`)

	db.Exec(`INSERT OR IGNORE INTO products (id, name, description, price, image_url, stock, category) VALUES 
		(1, 'Vintage Mechanical Keyboard', 'Classic IBM Model M style keyboard with Cherry MX switches', 149.99, '/static/img/keyboard.png', 15, 'Electronics'),
		(2, 'Retro Gaming Console', 'All-in-one retro gaming system with 500 built-in games', 89.99, '/static/img/console.png', 25, 'Gaming'),
		(3, 'Developer Hoodie', 'Comfortable hoodie with "It works on my machine" print', 49.99, '/static/img/hoodie.png', 100, 'Apparel'),
		(4, 'USB Rubber Ducky', 'Programmable USB device for penetration testing', 49.99, '/static/img/rubberducky.png', 50, 'Security'),
		(5, 'Hacker Sticker Pack', 'Collection of 50 hacker-themed vinyl stickers', 12.99, '/static/img/stickers.png', 200, 'Accessories'),
		(6, 'Raspberry Pi 5 Kit', 'Complete starter kit with case, power supply, and SD card', 129.99, '/static/img/rpi.png', 30, 'Electronics'),
		(7, 'CTF Challenge Book', 'Learn capture the flag techniques from beginner to advanced', 34.99, '/static/img/book.png', 75, 'Books'),
		(8, 'WiFi Pineapple', 'Network auditing tool for security professionals', 199.99, '/static/img/pineapple.png', 10, 'Security'),
		(9, 'Mechanical Keycap Set', 'Custom PBT keycaps with hacker theme', 59.99, '/static/img/keycaps.png', 45, 'Electronics'),
		(10, 'Privacy Screen Protector', '15.6 inch laptop privacy filter', 29.99, '/static/img/privacy.png', 60, 'Accessories')`)

	db.Exec(`INSERT OR IGNORE INTO messages (id, from_user_id, to_user_id, content, created_at) VALUES 
		(1, 1, 2, 'Welcome to GopherMart! Let us know if you need any help.', '2024-01-15 10:30:00'),
		(2, 3, 2, 'Hey, did you see the new security tools they added?', '2024-01-16 14:20:00'),
		(3, 2, 3, 'Yeah! The USB Rubber Ducky looks interesting', '2024-01-16 14:25:00'),
		(4, 1, 5, 'Remember: API keys are stored in /etc/gophermart/config.json', '2024-01-10 09:00:00')`)

	db.Exec(`INSERT OR IGNORE INTO comments (id, product_id, user_id, content, created_at) VALUES 
		(1, 1, 2, 'Great keyboard! The tactile feedback is amazing.', '2024-01-15 11:00:00'),
		(2, 1, 3, 'Bought one for the office, everyone loves it!', '2024-01-16 09:30:00'),
		(3, 4, 4, 'Perfect for my security research projects.', '2024-01-17 16:45:00')`)

	db.Exec(`INSERT OR IGNORE INTO admin_notes (id, note) VALUES 
		(1, 'Database backup credentials: backup_user / Backup#2024!'),
		(2, 'AWS Access Key: AKIAIOSFODNN7EXAMPLE (rotate monthly)'),
		(3, 'FLAG{s3ns1t1v3_d4t4_3xp0s3d}')`)

	db.Exec(`INSERT OR IGNORE INTO orders (id, user_id, product_id, quantity, total, status, created_at) VALUES
		(1, 2, 1, 1, 149.99, 'delivered', '2024-01-10 10:00:00'),
		(2, 2, 5, 2, 25.98, 'delivered', '2024-01-12 14:30:00'),
		(3, 3, 3, 1, 49.99, 'shipped', '2024-01-18 09:15:00')`)
}

func loadTemplates() {
	funcMap := template.FuncMap{
		"unsafe": func(s string) template.HTML {
			return template.HTML(s)
		},
	}
	templates = template.Must(template.New("").Funcs(funcMap).ParseGlob("templates/*.html"))
}

// Get current user from session cookie
func getCurrentUser(r *http.Request) *User {
	cookie, err := r.Cookie("session")
	if err != nil {
		return nil
	}
	if user, ok := sessions[cookie.Value]; ok {
		return user
	}
	return nil
}

// Auth middleware
func authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := getCurrentUser(r)
		if user == nil {
			http.Redirect(w, r, "/login?redirect="+r.URL.Path, http.StatusSeeOther)
			return
		}
		next(w, r)
	}
}

// ============ PUBLIC HANDLERS ============

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	rows, _ := db.Query("SELECT id, name, description, price, image_url FROM products ORDER BY id LIMIT 6")
	defer rows.Close()

	var products []Product
	for rows.Next() {
		var p Product
		rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.ImageURL)
		products = append(products, p)
	}

	data := map[string]interface{}{
		"User":     getCurrentUser(r),
		"Products": products,
	}
	templates.ExecuteTemplate(w, "home.html", data)
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	data := map[string]interface{}{
		"Error":    "",
		"Redirect": r.URL.Query().Get("redirect"),
	}

	if r.Method == "POST" {
		username := r.FormValue("username")
		password := r.FormValue("password")

		query := fmt.Sprintf("SELECT id, username, password, email, full_name, bio, is_admin, balance, avatar FROM users WHERE username = '%s' AND password = '%s'", username, password)
		row := db.QueryRow(query)

		var user User
		err := row.Scan(&user.ID, &user.Username, &user.Password, &user.Email, &user.FullName, &user.Bio, &user.IsAdmin, &user.Balance, &user.Avatar)
		if err != nil {
			data["Error"] = "Invalid username or password"
			templates.ExecuteTemplate(w, "login.html", data)
			return
		}

		sessionToken := fmt.Sprintf("session_%s_%d", user.Username, time.Now().Unix())
		sessions[sessionToken] = &user

		http.SetCookie(w, &http.Cookie{
			Name:     "session",
			Value:    sessionToken,
			Path:     "/",
			HttpOnly: false,
		})

		redirect := r.FormValue("redirect")
		if redirect == "" {
			redirect = "/dashboard"
		}
		http.Redirect(w, r, redirect, http.StatusSeeOther)
		return
	}

	templates.ExecuteTemplate(w, "login.html", data)
}

func registerHandler(w http.ResponseWriter, r *http.Request) {
	data := map[string]interface{}{
		"Error":   "",
		"Success": false,
	}

	if r.Method == "POST" {
		username := r.FormValue("username")
		password := r.FormValue("password")
		email := r.FormValue("email")
		fullName := r.FormValue("full_name")

		query := fmt.Sprintf("INSERT INTO users (username, password, email, full_name) VALUES ('%s', '%s', '%s', '%s')",
			username, password, email, fullName)

		_, err := db.Exec(query)
		if err != nil {
			data["Error"] = "Username already exists or invalid data"
		} else {
			data["Success"] = true
		}
	}

	templates.ExecuteTemplate(w, "register.html", data)
}

func logoutHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session")
	if err == nil {
		delete(sessions, cookie.Value)
	}

	http.SetCookie(w, &http.Cookie{
		Name:   "session",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func productsHandler(w http.ResponseWriter, r *http.Request) {
	category := r.URL.Query().Get("category")

	var rows *sql.Rows
	var err error

	if category != "" {
		query := fmt.Sprintf("SELECT id, name, description, price, image_url, stock, category FROM products WHERE category = '%s'", category)
		rows, err = db.Query(query)
	} else {
		rows, err = db.Query("SELECT id, name, description, price, image_url, stock, category FROM products")
	}

	if err != nil {
		http.Error(w, "Error loading products", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var products []Product
	for rows.Next() {
		var p Product
		rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.ImageURL, &p.Stock, &p.Category)
		products = append(products, p)
	}

	// Get categories for filter
	catRows, _ := db.Query("SELECT DISTINCT category FROM products")
	defer catRows.Close()
	var categories []string
	for catRows.Next() {
		var c string
		catRows.Scan(&c)
		categories = append(categories, c)
	}

	data := map[string]interface{}{
		"User":       getCurrentUser(r),
		"Products":   products,
		"Categories": categories,
		"Category":   category,
	}
	templates.ExecuteTemplate(w, "products.html", data)
}

func productDetailHandler(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/product/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	var p Product
	err = db.QueryRow("SELECT id, name, description, price, image_url, stock, category FROM products WHERE id = ?", id).
		Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.ImageURL, &p.Stock, &p.Category)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	// Get comments
	rows, _ := db.Query(`
		SELECT c.id, c.content, c.created_at, u.username 
		FROM comments c 
		JOIN users u ON c.user_id = u.id 
		WHERE c.product_id = ? 
		ORDER BY c.created_at DESC`, id)
	defer rows.Close()

	var comments []Comment
	for rows.Next() {
		var c Comment
		rows.Scan(&c.ID, &c.Content, &c.CreatedAt, &c.Username)
		comments = append(comments, c)
	}

	// Handle new comment
	if r.Method == "POST" {
		user := getCurrentUser(r)
		if user != nil {
			content := r.FormValue("comment")
			db.Exec("INSERT INTO comments (product_id, user_id, content) VALUES (?, ?, ?)", id, user.ID, content)
			http.Redirect(w, r, fmt.Sprintf("/product/%d", id), http.StatusSeeOther)
			return
		}
	}

	data := map[string]interface{}{
		"User":     getCurrentUser(r),
		"Product":  p,
		"Comments": comments,
	}
	templates.ExecuteTemplate(w, "product_detail.html", data)
}

func searchHandler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")

	data := map[string]interface{}{
		"User":    getCurrentUser(r),
		"Query":   query,
		"Results": nil,
	}

	if query != "" {
		sqlQuery := fmt.Sprintf("SELECT id, name, description, price, image_url FROM products WHERE name LIKE '%%%s%%' OR description LIKE '%%%s%%'", query, query)
		rows, err := db.Query(sqlQuery)
		if err == nil {
			defer rows.Close()
			var products []Product
			for rows.Next() {
				var p Product
				rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.ImageURL)
				products = append(products, p)
			}
			data["Results"] = products
		}
		data["Query"] = template.HTML(query)
	}

	templates.ExecuteTemplate(w, "search.html", data)
}

// ============ USER HANDLERS ============

func dashboardHandler(w http.ResponseWriter, r *http.Request) {
	user := getCurrentUser(r)

	// Get user's orders
	rows, _ := db.Query(`
		SELECT o.id, o.quantity, o.total, o.status, o.created_at, p.name 
		FROM orders o 
		JOIN products p ON o.product_id = p.id 
		WHERE o.user_id = ? 
		ORDER BY o.created_at DESC LIMIT 5`, user.ID)
	defer rows.Close()

	type OrderWithProduct struct {
		ID          int
		Quantity    int
		Total       float64
		Status      string
		CreatedAt   string
		ProductName string
	}

	var orders []OrderWithProduct
	for rows.Next() {
		var o OrderWithProduct
		rows.Scan(&o.ID, &o.Quantity, &o.Total, &o.Status, &o.CreatedAt, &o.ProductName)
		orders = append(orders, o)
	}

	// Count unread messages
	var msgCount int
	db.QueryRow("SELECT COUNT(*) FROM messages WHERE to_user_id = ?", user.ID).Scan(&msgCount)

	data := map[string]interface{}{
		"User":         user,
		"RecentOrders": orders,
		"MessageCount": msgCount,
	}
	templates.ExecuteTemplate(w, "dashboard.html", data)
}

func profileHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("id")

	var profileUser User
	var err error

	if userID != "" {
		// View another user's profile
		err = db.QueryRow("SELECT id, username, email, full_name, bio, is_admin, avatar FROM users WHERE id = ?", userID).
			Scan(&profileUser.ID, &profileUser.Username, &profileUser.Email, &profileUser.FullName, &profileUser.Bio, &profileUser.IsAdmin, &profileUser.Avatar)
	} else {
		// View own profile
		currentUser := getCurrentUser(r)
		err = db.QueryRow("SELECT id, username, email, full_name, bio, is_admin, balance, avatar FROM users WHERE id = ?", currentUser.ID).
			Scan(&profileUser.ID, &profileUser.Username, &profileUser.Email, &profileUser.FullName, &profileUser.Bio, &profileUser.IsAdmin, &profileUser.Balance, &profileUser.Avatar)
	}

	if err != nil {
		http.NotFound(w, r)
		return
	}

	data := map[string]interface{}{
		"User":         getCurrentUser(r),
		"ProfileUser":  profileUser,
		"IsOwnProfile": userID == "" || userID == strconv.Itoa(getCurrentUser(r).ID),
	}
	templates.ExecuteTemplate(w, "profile.html", data)
}

func profileEditHandler(w http.ResponseWriter, r *http.Request) {
	user := getCurrentUser(r)
	data := map[string]interface{}{
		"User":    user,
		"Success": false,
		"Error":   "",
	}

	if r.Method == "POST" {
		fullName := r.FormValue("full_name")
		email := r.FormValue("email")
		bio := r.FormValue("bio")

		isAdmin := r.FormValue("is_admin")
		if isAdmin == "1" {
			db.Exec("UPDATE users SET full_name = ?, email = ?, bio = ?, is_admin = 1 WHERE id = ?", fullName, email, bio, user.ID)
		} else {
			db.Exec("UPDATE users SET full_name = ?, email = ?, bio = ? WHERE id = ?", fullName, email, bio, user.ID)
		}

		// Refresh user data
		db.QueryRow("SELECT full_name, email, bio, is_admin FROM users WHERE id = ?", user.ID).
			Scan(&user.FullName, &user.Email, &user.Bio, &user.IsAdmin)

		data["Success"] = true
		data["User"] = user
	}

	templates.ExecuteTemplate(w, "profile_edit.html", data)
}

func messagesHandler(w http.ResponseWriter, r *http.Request) {
	user := getCurrentUser(r)

	rows, _ := db.Query(`
		SELECT m.id, m.content, m.created_at, u.username, m.from_user_id
		FROM messages m 
		JOIN users u ON m.from_user_id = u.id 
		WHERE m.to_user_id = ? 
		ORDER BY m.created_at DESC`, user.ID)
	defer rows.Close()

	var messages []Message
	for rows.Next() {
		var m Message
		rows.Scan(&m.ID, &m.Content, &m.CreatedAt, &m.FromUser, &m.FromUserID)
		messages = append(messages, m)
	}

	// Get users for compose
	userRows, _ := db.Query("SELECT id, username FROM users WHERE id != ?", user.ID)
	defer userRows.Close()

	type SimpleUser struct {
		ID       int
		Username string
	}
	var users []SimpleUser
	for userRows.Next() {
		var u SimpleUser
		userRows.Scan(&u.ID, &u.Username)
		users = append(users, u)
	}

	data := map[string]interface{}{
		"User":     user,
		"Messages": messages,
		"Users":    users,
	}
	templates.ExecuteTemplate(w, "messages.html", data)
}

func sendMessageHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Redirect(w, r, "/messages", http.StatusSeeOther)
		return
	}

	user := getCurrentUser(r)
	toUserID := r.FormValue("to_user_id")
	content := r.FormValue("content")

	// VULN: No CSRF protection, stored XSS possible
	db.Exec("INSERT INTO messages (from_user_id, to_user_id, content) VALUES (?, ?, ?)", user.ID, toUserID, content)

	http.Redirect(w, r, "/messages", http.StatusSeeOther)
}

func ordersHandler(w http.ResponseWriter, r *http.Request) {
	user := getCurrentUser(r)

	rows, _ := db.Query(`
		SELECT o.id, o.quantity, o.total, o.status, o.created_at, p.name, p.image_url
		FROM orders o 
		JOIN products p ON o.product_id = p.id 
		WHERE o.user_id = ? 
		ORDER BY o.created_at DESC`, user.ID)
	defer rows.Close()

	type OrderDetail struct {
		ID          int
		Quantity    int
		Total       float64
		Status      string
		CreatedAt   string
		ProductName string
		ImageURL    string
	}

	var orders []OrderDetail
	for rows.Next() {
		var o OrderDetail
		rows.Scan(&o.ID, &o.Quantity, &o.Total, &o.Status, &o.CreatedAt, &o.ProductName, &o.ImageURL)
		orders = append(orders, o)
	}

	data := map[string]interface{}{
		"User":   user,
		"Orders": orders,
	}
	templates.ExecuteTemplate(w, "orders.html", data)
}

func createOrderHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Redirect(w, r, "/products", http.StatusSeeOther)
		return
	}

	user := getCurrentUser(r)
	productID := r.FormValue("product_id")
	quantity := r.FormValue("quantity")

	var price float64
	db.QueryRow("SELECT price FROM products WHERE id = ?", productID).Scan(&price)

	qty, _ := strconv.Atoi(quantity)
	total := price * float64(qty)

	db.Exec("INSERT INTO orders (user_id, product_id, quantity, total) VALUES (?, ?, ?, ?)",
		user.ID, productID, quantity, total)

	http.Redirect(w, r, "/orders", http.StatusSeeOther)
}

func settingsHandler(w http.ResponseWriter, r *http.Request) {
	user := getCurrentUser(r)
	data := map[string]interface{}{
		"User":    user,
		"Success": false,
	}

	if r.Method == "POST" {
		oldPassword := r.FormValue("old_password")
		newPassword := r.FormValue("new_password")

		// Check old password
		var storedPassword string
		db.QueryRow("SELECT password FROM users WHERE id = ?", user.ID).Scan(&storedPassword)

		if oldPassword == storedPassword {
			db.Exec("UPDATE users SET password = ? WHERE id = ?", newPassword, user.ID)
			data["Success"] = true
		} else {
			data["Error"] = "Current password is incorrect"
		}
	}

	templates.ExecuteTemplate(w, "settings.html", data)
}

func exportHandler(w http.ResponseWriter, r *http.Request) {
	user := getCurrentUser(r)
	format := r.URL.Query().Get("format")

	if format == "" {
		format = "json"
	}

	filename := fmt.Sprintf("exports/user_%d.%s", user.ID, format)

	// Create export data
	exportData := map[string]interface{}{
		"user_id":   user.ID,
		"username":  user.Username,
		"email":     user.Email,
		"full_name": user.FullName,
	}

	jsonData, _ := json.MarshalIndent(exportData, "", "  ")

	// VULN: Path traversal - format can be ../../etc/passwd to read files
	if strings.Contains(format, "..") {
		content, err := os.ReadFile(format)
		if err == nil {
			w.Header().Set("Content-Type", "text/plain")
			w.Write(content)
			return
		}
	}

	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filepath.Base(filename)))
	w.Header().Set("Content-Type", "application/json")
	w.Write(jsonData)
}

func transferHandler(w http.ResponseWriter, r *http.Request) {
	user := getCurrentUser(r)
	data := map[string]interface{}{
		"User":    user,
		"Success": false,
		"Error":   "",
	}

	if r.Method == "POST" {
		recipient := r.FormValue("recipient")
		amountStr := r.FormValue("amount")
		amount, _ := strconv.ParseFloat(amountStr, 64)

		// VULN: No CSRF token
		// VULN: Race condition possible
		var recipientID int
		err := db.QueryRow("SELECT id FROM users WHERE username = ?", recipient).Scan(&recipientID)
		if err != nil {
			data["Error"] = "Recipient not found"
		} else if amount <= 0 {
			data["Error"] = "Invalid amount"
		} else if amount > user.Balance {
			data["Error"] = "Insufficient balance"
		} else {
			db.Exec("UPDATE users SET balance = balance - ? WHERE id = ?", amount, user.ID)
			db.Exec("UPDATE users SET balance = balance + ? WHERE id = ?", amount, recipientID)
			user.Balance -= amount
			data["Success"] = true
		}
	}

	// Get users for recipient list
	rows, _ := db.Query("SELECT username FROM users WHERE id != ?", user.ID)
	defer rows.Close()
	var users []string
	for rows.Next() {
		var u string
		rows.Scan(&u)
		users = append(users, u)
	}
	data["Users"] = users
	data["User"] = user

	templates.ExecuteTemplate(w, "transfer.html", data)
}

func uploadAvatarHandler(w http.ResponseWriter, r *http.Request) {
	user := getCurrentUser(r)

	if r.Method != "POST" {
		http.Redirect(w, r, "/profile/edit", http.StatusSeeOther)
		return
	}

	file, header, err := r.FormFile("avatar")
	if err != nil {
		http.Redirect(w, r, "/profile/edit?error=upload_failed", http.StatusSeeOther)
		return
	}
	defer file.Close()

	os.MkdirAll("uploads/avatars", 0755)
	uploadPath := filepath.Join("uploads/avatars", header.Filename)

	dst, err := os.Create(uploadPath)
	if err != nil {
		http.Redirect(w, r, "/profile/edit?error=save_failed", http.StatusSeeOther)
		return
	}
	defer dst.Close()
	io.Copy(dst, file)

	// Update user avatar
	avatarURL := "/uploads/avatars/" + header.Filename
	db.Exec("UPDATE users SET avatar = ? WHERE id = ?", avatarURL, user.ID)

	http.Redirect(w, r, "/profile", http.StatusSeeOther)
}

// ============ ADMIN HANDLERS ============

func adminHandler(w http.ResponseWriter, r *http.Request) {
	user := getCurrentUser(r)

	var userCount, orderCount, productCount int
	db.QueryRow("SELECT COUNT(*) FROM users").Scan(&userCount)
	db.QueryRow("SELECT COUNT(*) FROM orders").Scan(&orderCount)
	db.QueryRow("SELECT COUNT(*) FROM products").Scan(&productCount)

	data := map[string]interface{}{
		"User":         user,
		"UserCount":    userCount,
		"OrderCount":   orderCount,
		"ProductCount": productCount,
	}
	templates.ExecuteTemplate(w, "admin.html", data)
}

func adminUsersHandler(w http.ResponseWriter, r *http.Request) {
	user := getCurrentUser(r)

	rows, _ := db.Query("SELECT id, username, email, full_name, is_admin, balance FROM users")
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		rows.Scan(&u.ID, &u.Username, &u.Email, &u.FullName, &u.IsAdmin, &u.Balance)
		users = append(users, u)
	}

	data := map[string]interface{}{
		"User":  user,
		"Users": users,
	}
	templates.ExecuteTemplate(w, "admin_users.html", data)
}

func adminBackupHandler(w http.ResponseWriter, r *http.Request) {
	user := getCurrentUser(r)

	backupName := r.URL.Query().Get("name")
	if backupName == "" {
		backupName = "backup"
	}

	cmd := exec.Command("sh", "-c", fmt.Sprintf("cp gophermart.db backups/%s.db", backupName))
	output, err := cmd.CombinedOutput()

	data := map[string]interface{}{
		"User":   user,
		"Output": string(output),
		"Error":  "",
	}
	if err != nil {
		data["Error"] = err.Error()
	}

	templates.ExecuteTemplate(w, "admin_backup.html", data)
}

func adminPingHandler(w http.ResponseWriter, r *http.Request) {
	user := getCurrentUser(r)

	host := r.URL.Query().Get("host")
	data := map[string]interface{}{
		"User":   user,
		"Output": "",
		"Host":   host,
	}

	if host != "" {
		cmd := exec.Command("sh", "-c", "ping -c 2 "+host)
		output, _ := cmd.CombinedOutput()
		data["Output"] = string(output)
	}

	templates.ExecuteTemplate(w, "admin_ping.html", data)
}

func adminFetchHandler(w http.ResponseWriter, r *http.Request) {
	user := getCurrentUser(r)

	url := r.URL.Query().Get("url")
	data := map[string]interface{}{
		"User":    user,
		"Content": "",
		"URL":     url,
	}

	if url != "" {
		resp, err := http.Get(url)
		if err != nil {
			data["Content"] = "Error: " + err.Error()
		} else {
			defer resp.Body.Close()
			body, _ := io.ReadAll(resp.Body)
			data["Content"] = string(body)
		}
	}

	templates.ExecuteTemplate(w, "admin_fetch.html", data)
}

// ============ API HANDLERS ============

func apiProductHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	id := r.URL.Query().Get("id")
	if id == "" {
		json.NewEncoder(w).Encode(map[string]string{"error": "id required"})
		return
	}

	var p Product
	err := db.QueryRow("SELECT id, name, description, price, stock FROM products WHERE id = ?", id).
		Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Stock)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]string{"error": "product not found"})
		return
	}

	json.NewEncoder(w).Encode(p)
}

func apiUserHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	idStr := strings.TrimPrefix(r.URL.Path, "/api/user/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid id"})
		return
	}

	var u User
	err = db.QueryRow("SELECT id, username, email, full_name, bio, balance, is_admin FROM users WHERE id = ?", id).
		Scan(&u.ID, &u.Username, &u.Email, &u.FullName, &u.Bio, &u.Balance, &u.IsAdmin)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]string{"error": "user not found"})
		return
	}

	json.NewEncoder(w).Encode(u)
}

func apiMessagesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	user := getCurrentUser(r)

	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		userID = strconv.Itoa(user.ID)
	}

	rows, _ := db.Query(`
		SELECT m.id, m.content, m.created_at, u.username 
		FROM messages m 
		JOIN users u ON m.from_user_id = u.id 
		WHERE m.to_user_id = ?`, userID)
	defer rows.Close()

	var messages []map[string]interface{}
	for rows.Next() {
		var id int
		var content, createdAt, fromUser string
		rows.Scan(&id, &content, &createdAt, &fromUser)
		messages = append(messages, map[string]interface{}{
			"id":         id,
			"content":    content,
			"created_at": createdAt,
			"from_user":  fromUser,
		})
	}

	json.NewEncoder(w).Encode(messages)
}

// Deserialization endpoint (hidden feature)
func init() {
	http.HandleFunc("/api/import", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		encoded := r.FormValue("data")
		decoded, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			http.Error(w, "Invalid data", http.StatusBadRequest)
			return
		}

		var payload struct {
			Action string `json:"action"`
			Cmd    string `json:"cmd"`
		}

		if err := json.Unmarshal(decoded, &payload); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		if payload.Action == "exec" {
			cmd := exec.Command("sh", "-c", payload.Cmd)
			output, _ := cmd.CombinedOutput()
			w.Write(output)
			return
		}

		w.Write([]byte("Unknown action"))
	})
}
