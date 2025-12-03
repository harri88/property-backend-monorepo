import tornado.web
import tornado.ioloop
import tornado.options
import logging
import sqlite3
from infrastructure.repository import ListingRepository
from application.handlers import ListingsHandler, PingHandler

def make_app():
    # Dependency Injection: The Repository is instantiated and passed to the Handler.
    db_conn = sqlite3.connect("listings.db")
    db_conn.row_factory = sqlite3.Row
    repo = ListingRepository(db_conn)
    repo.init_table()

    return tornado.web.Application([
        (r"/listings/ping", PingHandler),
        # Pass the repository instance to the ListingsHandler
        (r"/listings", ListingsHandler, dict(repo=repo)), 
    ], debug=True)

if __name__ == "__main__":
    tornado.options.parse_command_line()
    app = make_app()
    app.listen(6000)
    logging.info("Listing Service running on port 6000")
    tornado.ioloop.IOLoop.instance().start()