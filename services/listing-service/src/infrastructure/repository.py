import sqlite3

class ListingRepository:
    """Handles direct database interactions for the Listing entity."""
    
    def __init__(self, db_conn: sqlite3.Connection):
        self.db = db_conn

    def init_table(self):
        """Ensures the listings table exists."""
        cursor = self.db.cursor()
        cursor.execute(
            "CREATE TABLE IF NOT EXISTS 'listings' ("
            + "id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,"
            + "user_id INTEGER NOT NULL,"
            + "listing_type TEXT NOT NULL,"
            + "price INTEGER NOT NULL,"
            + "created_at INTEGER NOT NULL,"
            + "updated_at INTEGER NOT NULL"
            + ");"
        )
        self.db.commit()

    def get_listings(self, limit: int, offset: int, user_id: int | None):
        """Fetches listings from the database with optional filtering."""
        query = "SELECT * FROM listings"
        args = []
        
        if user_id:
            query += " WHERE user_id=?"
            args.append(user_id)
        
        query += " ORDER BY created_at DESC LIMIT ? OFFSET ?"
        args.extend([limit, offset])
        
        cursor = self.db.cursor()
        return cursor.execute(query, tuple(args)).fetchall()

    def create(self, user_id: int, listing_type: str, price: int, timestamp: int) -> int | None:
        """Inserts a new listing and returns the ID."""
        cursor = self.db.cursor()
        cursor.execute(
            "INSERT INTO 'listings' (user_id, listing_type, price, created_at, updated_at) VALUES (?, ?, ?, ?, ?)",
            (user_id, listing_type, price, timestamp, timestamp)
        )
        self.db.commit()
        return cursor.lastrowid