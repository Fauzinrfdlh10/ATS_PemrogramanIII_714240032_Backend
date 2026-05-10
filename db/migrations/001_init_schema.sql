CREATE TABLE IF NOT EXISTS films (
  id BIGSERIAL PRIMARY KEY,
  title VARCHAR(255) NOT NULL UNIQUE,
  genre VARCHAR(100),
  duration_minutes INT NOT NULL CHECK (duration_minutes > 0),
  rating VARCHAR(10),
  release_date DATE NOT NULL,
  description TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS studios (
  id BIGSERIAL PRIMARY KEY,
  name VARCHAR(255) NOT NULL UNIQUE,
  capacity INT NOT NULL CHECK (capacity > 0),
  location VARCHAR(255) NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS jadwals (
  id BIGSERIAL PRIMARY KEY,
  film_id BIGINT NOT NULL REFERENCES films(id) ON DELETE CASCADE,
  studio_id BIGINT NOT NULL REFERENCES studios(id) ON DELETE RESTRICT,
  showtime TIMESTAMPTZ NOT NULL,
  ticket_price BIGINT NOT NULL CHECK (ticket_price >= 0),
  available_seats INT NOT NULL CHECK (available_seats >= 0),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS transaksis (
  id BIGSERIAL PRIMARY KEY,
  order_id VARCHAR(50) NOT NULL UNIQUE,
  jadwal_id BIGINT NOT NULL REFERENCES jadwals(id) ON DELETE RESTRICT,
  film_id BIGINT NOT NULL REFERENCES films(id) ON DELETE CASCADE,
  studio_id BIGINT NOT NULL REFERENCES studios(id) ON DELETE CASCADE,
  ticket_price BIGINT NOT NULL CHECK (ticket_price >= 0),
  quantity INT NOT NULL CHECK (quantity > 0),
  total_amount BIGINT NOT NULL CHECK (total_amount >= 0),
  status VARCHAR(30) NOT NULL CHECK (status IN ('pending', 'completed', 'cancelled')),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_films_title ON films(title);
CREATE INDEX IF NOT EXISTS idx_studios_name ON studios(name);
CREATE INDEX IF NOT EXISTS idx_jadwals_showtime ON jadwals(showtime);
CREATE INDEX IF NOT EXISTS idx_jadwals_film_id ON jadwals(film_id);
CREATE INDEX IF NOT EXISTS idx_jadwals_studio_id ON jadwals(studio_id);
CREATE INDEX IF NOT EXISTS idx_transaksis_order_id ON transaksis(order_id);
CREATE INDEX IF NOT EXISTS idx_transaksis_created_at ON transaksis(created_at);
CREATE INDEX IF NOT EXISTS idx_transaksis_status ON transaksis(status);
