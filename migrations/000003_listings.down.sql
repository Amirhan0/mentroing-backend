DROP TABLE IF EXISTS favorites CASCADE;
DROP TABLE IF EXISTS listing_images CASCADE;
DROP TABLE IF EXISTS listings CASCADE;

DROP INDEX IF EXISTS idx_listings_seller;
DROP INDEX IF EXISTS idx_listings_category;
DROP INDEX IF EXISTS idx_listings_search;
DROP INDEX IF EXISTS idx_listings_attributes;
DROP INDEX IF EXISTS idx_listings_geo;
DROP INDEX IF EXISTS idx_favorites_user;
