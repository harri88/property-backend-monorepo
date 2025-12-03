import tornado.web
import tornado.gen
import logging
import json
import time

# --- Base Handler for JSON responses (Utility) ---
class BaseHandler(tornado.web.RequestHandler):
    """Base handler to simplify JSON writing."""
    def write_json(self, obj, status_code=200):
        self.set_header("Content-Type", "application/json")
        self.set_status(status_code)
        self.write(json.dumps(obj))

# --- Ping Handler (Simple Health Check) ---
class PingHandler(tornado.web.RequestHandler):
    @tornado.gen.coroutine
    def get(self):
        self.write("pong!")

# --- Listings Handler (Main Business Logic) ---
class ListingsHandler(BaseHandler):
    
    def initialize(self, repo):
        # The ListingRepository is injected here (Dependency Injection)
        self.repo = repo

    @tornado.gen.coroutine
    def get(self):
        """Retrieve a list of listings with pagination and optional user_id filter."""
        
        # 1. Parsing and Validation
        errors = []
        
        # Pagination
        page_num_str = self.get_argument("page_num", "1")
        page_size_str = self.get_argument("page_size", "10")
        try:
            page_num = int(page_num_str)
            page_size = int(page_size_str)
            if page_num < 1 or page_size < 1:
                errors.append("page_num and page_size must be positive integers.")
        except ValueError:
            errors.append("page_num and page_size must be valid integers.")

        # Optional user_id filter
        user_id_str = self.get_argument("user_id", None)
        user_id = None
        if user_id_str is not None:
            try:
                user_id = int(user_id_str)
            except ValueError:
                errors.append("invalid user_id. Must be an integer.")

        if errors:
            self.write_json({"result": False, "errors": errors}, status_code=400)
            return

        offset = (page_num - 1) * page_size
        
        # 2. Call Infrastructure (Repository)
        # Note: The handler only calls the repo; it doesn't know or care if it's SQLite or Postgres.
        results = self.repo.get_listings(page_size, offset, user_id)

        listings = []
        fields = ["id", "user_id", "listing_type", "price", "created_at", "updated_at"]
        for row in results:
            listings.append({field: row[field] for field in fields})

        self.write_json({"result": True, "listings": listings})

    @tornado.gen.coroutine
    def post(self):
        """Create a new listing."""
        
        # 1. Parameter Collection and Validation
        errors = []
        user_id_val = self._validate_user_id(self.get_argument("user_id", None), errors)
        listing_type_val = self._validate_listing_type(self.get_argument("listing_type", None), errors)
        price_val = self._validate_price(self.get_argument("price", None), errors)
        time_now = int(time.time() * 1e6) # Microseconds

        if len(errors) > 0:
            self.write_json({"result": False, "errors": errors}, status_code=400)
            return

        # 2. Call Infrastructure (Repository)
        last_id = self.repo.create(user_id_val, listing_type_val, price_val, time_now)

        if last_id is None:
            self.write_json({"result": False, "errors": ["Error while adding listing to db"]}, status_code=500)
            return

        listing = dict(
            id=last_id,
            user_id=user_id_val,
            listing_type=listing_type_val,
            price=price_val,
            created_at=time_now,
            updated_at=time_now
        )

        self.write_json({"result": True, "listing": listing}, status_code=201)

    # --- Validation Methods (Part of Handler's responsibility) ---

    def _validate_user_id(self, user_id_str, errors):
        if user_id_str is None:
            errors.append("user_id is required.")
            return None
        try:
            user_id = int(user_id_str)
            if user_id < 1:
                errors.append("user_id must be a positive integer.")
                return None
            return user_id
        except ValueError:
            errors.append("invalid user_id format. Must be an integer.")
            return None

    def _validate_listing_type(self, listing_type, errors):
        if listing_type is None:
            errors.append("listing_type is required.")
            return None
        if listing_type not in {"rent", "sale"}:
            errors.append("invalid listing_type. Supported values: 'rent', 'sale'")
            return None
        return listing_type

    def _validate_price(self, price_str, errors):
        if price_str is None:
            errors.append("price is required.")
            return None
        try:
            price = int(price_str)
        except ValueError:
            errors.append("invalid price format. Must be an integer")
            return None

        if price < 1:
            errors.append("price must be greater than 0")
            return None
        return price