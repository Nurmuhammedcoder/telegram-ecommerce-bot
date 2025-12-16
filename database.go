package main

import (
    "database/sql"
    "log"
    _ "modernc.org/sqlite"
)

type Product struct {
    ID          int
    Name        string
    Description string
    Price       float64
    ImageURL    string
    Stock       int
}

type CartItem struct {
    UserID    int64
    ProductID int
    Quantity  int
}

func initDB() *sql.DB {
    db, err := sql.Open("sqlite", "./shop.db")
    if err != nil {
        log.Fatal(err)
    }

    // Create products table
    createProductsTable := `
    CREATE TABLE IF NOT EXISTS products (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        name TEXT NOT NULL,
        description TEXT,
        price REAL NOT NULL,
        image_url TEXT,
        stock INTEGER DEFAULT 0
    );`

    // Create cart table
    createCartTable := `
    CREATE TABLE IF NOT EXISTS cart (
        user_id INTEGER NOT NULL,
        product_id INTEGER NOT NULL,
        quantity INTEGER DEFAULT 1,
        PRIMARY KEY (user_id, product_id)
    );`

    // Create orders table
    createOrdersTable := `
    CREATE TABLE IF NOT EXISTS orders (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        user_id INTEGER NOT NULL,
        total REAL NOT NULL,
        created_at DATETIME DEFAULT CURRENT_TIMESTAMP
    );`

    _, err = db.Exec(createProductsTable)
    if err != nil {
        log.Fatal(err)
    }

    _, err = db.Exec(createCartTable)
    if err != nil {
        log.Fatal(err)
    }

    _, err = db.Exec(createOrdersTable)
    if err != nil {
        log.Fatal(err)
    }

    log.Println("Database initialized successfully!")
    return db
}

func addProduct(db *sql.DB, name, description, imageURL string, price float64, stock int) error {
    query := `INSERT INTO products (name, description, price, image_url, stock) VALUES (?, ?, ?, ?, ?)`
    _, err := db.Exec(query, name, description, price, imageURL, stock)
    return err
}

func getAllProducts(db *sql.DB) ([]Product, error) {
    query := `SELECT id, name, description, price, image_url, stock FROM products WHERE stock > 0`
    rows, err := db.Query(query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var products []Product
    for rows.Next() {
        var p Product
        err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.ImageURL, &p.Stock)
        if err != nil {
            continue
        }
        products = append(products, p)
    }
    return products, nil
}