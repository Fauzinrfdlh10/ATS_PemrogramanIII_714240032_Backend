INSERT INTO films (title, genre, duration_minutes, rating, release_date, description)
VALUES
  ('Spider-Man: No Way Home', 'Action', 148, 'PG-13', '2021-12-17', 'Peter Parker menghadapi multiverse yang kacau.'),
  ('Dune: Part Two', 'Sci-Fi', 166, 'PG-13', '2024-03-01', 'Paul Atreides melanjutkan perang di Arrakis.'),
  ('Interstellar', 'Sci-Fi', 169, 'PG-13', '2014-11-07', 'Perjalanan lintas galaksi untuk mencari rumah baru.'),
  ('The Dark Knight', 'Action', 152, 'PG-13', '2008-07-18', 'Batman melawan Joker di Gotham.'),
  ('Parasite', 'Thriller', 132, 'R', '2019-05-30', 'Kisah dua keluarga dengan jurang sosial yang tajam.'),
  ('Coco', 'Animation', 105, 'PG', '2017-11-22', 'Perjalanan musik dan keluarga di dunia arwah.'),
  ('Top Gun: Maverick', 'Action', 130, 'PG-13', '2022-05-27', 'Maverick kembali melatih pilot muda.'),
  ('Oppenheimer', 'Drama', 180, 'R', '2023-07-21', 'Drama biografi ilmuwan proyek Manhattan.'),
  ('Inside Out 2', 'Animation', 96, 'PG', '2024-06-14', 'Emosi baru hadir dalam masa remaja Riley.'),
  ('Avatar: The Way of Water', 'Fantasy', 192, 'PG-13', '2022-12-16', 'Keluarga Sully menghadapi ancaman baru di Pandora.'),
  ('Lupin', 'Action', 148, 'PG-13', '2025-12-17', 'Pencuri ulung kembali beraksi dengan misteri baru.'),
  ('Dune: Part Three', 'Sci-Fi', 166, 'PG-13', '2026-03-01', 'Perang saudara di Arrakis mencapai puncaknya.'),
  ('Spirited Away', 'Animation', 125, 'PG', '2001-07-20', 'Gadis muda tersesat di dunia roh yang magis.'),
  ('The Godfather', 'Crime', 175, 'R', '1972-03-24', 'Kisah keluarg   a mafia Italia di Amerika.'),
  ('Forrest Gump', 'Drama', 142, 'PG-13', '1994-07-06', 'Hidup pria sederhana yang menjadi saksi sejarah.'),
  ('The Matrix', 'Sci-Fi', 136, 'R', '1999-03-31', 'Realitas hanyalah simulasi komputer.');

INSERT INTO studios (name, capacity, location)
VALUES
  ('Studio 1', 120, 'Main Floor'),
  ('Studio 2', 100, 'Main Floor'),
  ('Studio 3', 90, 'Second Floor'),
  ('Studio 4', 80, 'Second Floor'),
  ('Studio 5', 110, 'Second Floor'),
  ('Studio 6', 95, 'West Wing'),
  ('Studio 7', 70, 'West Wing'),
  ('Studio 8', 60, 'East Wing'),
  ('Studio 9', 140, 'Premium Hall'),
  ('IMAX', 150, 'Premium Hall');

INSERT INTO jadwals (film_id, studio_id, showtime, ticket_price, available_seats)
VALUES
  (1, 1, '2026-06-01T10:00:00Z', 50000, 120),
  (2, 2, '2026-06-01T13:00:00Z', 55000, 100),
  (3, 3, '2026-06-01T16:00:00Z', 48000, 90),
  (4, 4, '2026-06-01T19:00:00Z', 50000, 80),
  (5, 5, '2026-06-02T10:30:00Z', 47000, 110),
  (6, 6, '2026-06-02T13:30:00Z', 45000, 95),
  (7, 7, '2026-06-02T16:30:00Z', 52000, 70),
  (8, 8, '2026-06-02T19:30:00Z', 58000, 60),
  (9, 9, '2026-06-03T15:00:00Z', 60000, 140),
  (10, 10, '2026-06-03T20:00:00Z', 75000, 150);

INSERT INTO transaksis (order_id, jadwal_id, film_id, studio_id, ticket_price, quantity, total_amount, status)
VALUES
  ('TRX-20260601-001', 1, 1, 1, 50000, 2, 100000, 'completed'),
  ('TRX-20260601-002', 2, 2, 2, 55000, 3, 165000, 'completed'),
  ('TRX-20260601-003', 3, 3, 3, 48000, 1, 48000, 'pending'),
  ('TRX-20260601-004', 4, 4, 4, 50000, 4, 200000, 'completed'),
  ('TRX-20260602-005', 5, 5, 5, 47000, 2, 94000, 'cancelled'),
  ('TRX-20260602-006', 6, 6, 6, 45000, 3, 135000, 'completed'),
  ('TRX-20260602-007', 7, 7, 7, 52000, 2, 104000, 'pending'),
  ('TRX-20260602-008', 8, 8, 8, 58000, 1, 58000, 'completed'),
  ('TRX-20260603-009', 9, 9, 9, 60000, 5, 300000, 'completed'),
  ('TRX-20260603-010', 10, 10, 10, 75000, 2, 150000, 'completed');
