-- Вставка салонов (реальные адреса сети МужикиPRO в Екатеринбурге)
INSERT INTO salons (id, name, address, city) VALUES
    (1, 'Барбершоп МужикиPRO', 'Мельникова, 38', 'Екатеринбург'),
    (2, 'Барбершоп МужикиPRO', 'пр. Академика Сахарова, 39', 'Екатеринбург'),
    (3, 'Барбершоп МужикиPRO', 'ул. Куйбышева, 32', 'Екатеринбург'),
    (4, 'Барбершоп МужикиPRO', 'ул. Новгородцевой, 15', 'Екатеринбург'),
    (5, 'Барбершоп МужикиPRO', 'пр. Ленина, 97', 'Екатеринбург'),
    (6, 'Барбершоп МужикиPRO', 'ул. Старых Большевиков, 3', 'Екатеринбург')
ON CONFLICT (id) DO NOTHING;

-- Вставка мастеров (реальные имена из отзывов сети МужикиPRO)
INSERT INTO masters (id, full_name, specialization, salon_id) VALUES
    (101, 'Дмитрий Голубев', 'ТОП-мастер', 1),
    (102, 'Иван Иванов', 'Барбер', 1),
    (103, 'Каримов Васим', 'Барбер', 6),
    (104, 'Акрам Гафуров', 'Барбер', 2),
    (105, 'Максим Квашнин', 'Колорист', 3),
    (106, 'Аяз', 'Барбер', 4),
    (107, 'Саид', 'Барбер', 5)
ON CONFLICT (id) DO NOTHING;

-- Вставка пользователей
INSERT INTO users (id, name, avatar_url) VALUES
    (101, 'Иван Иванов', 'https://example.com/avatar/ivan.jpg'),
    (102, 'Ольга Иванова', 'https://example.com/avatar/olga.jpg'),
    (103, 'Дмитрий Васильев', 'https://example.com/avatar/dmitry.jpg'),
    (104, 'Анна Сидорова', 'https://example.com/avatar/anna.jpg'),
    (105, 'Пётр Петров', 'https://example.com/avatar/petr.jpg')
ON CONFLICT (id) DO NOTHING;

-- Вставка клиентов (компаний) - реальные адреса барбершопов МужикиPRO
INSERT INTO clients (id, city, full_address, short_address, chairs_count, curator_id, manager_id) VALUES
    (824716, 'Екатеринбург', 'Екатеринбург, ул. Мельникова, 38', 'Мельникова, 38', 4, 103, 103),
    (824717, 'Екатеринбург', 'Екатеринбург, пр. Академика Сахарова, 39', 'пр. Академика Сахарова, 39', 5, 103, 101),
    (824718, 'Екатеринбург', 'Екатеринбург, ул. Куйбышева, 32', 'Куйбышева, 32', 3, 102, 101),
    (824719, 'Екатеринбург', 'Екатеринбург, ул. Новгородцевой, 15', 'Новгородцевой, 15', 4, 102, 103),
    (824720, 'Екатеринбург', 'Екатеринбург, пр. Ленина, 97', 'пр. Ленина, 97', 6, 103, 102)
ON CONFLICT (id) DO NOTHING;

-- Связь клиентов с владельцами
INSERT INTO client_owners (client_id, user_id) VALUES
    (824716, 101),
    (824716, 102),
    (824717, 101),
    (824718, 102),
    (824719, 103),
    (824720, 104)
ON CONFLICT DO NOTHING;

-- Вставка событий для клиента 824716 (из примера тестового задания)
INSERT INTO events (id, client_id, created_at, created_by_id, title, comment, changes) VALUES
    (1, 824716, '2025-04-04T18:30:00Z', 101, 'Изменено количество кресел', 'Тут указываем часть комментария, если он есть', '3 → 4'),
    (2, 824716, '2025-04-03T15:20:00Z', 103, 'Обновлён адрес', '', 'ул. Ленина → ул. Мельникова'),
    (3, 824716, '2025-04-01T10:00:00Z', 103, 'Создана компания', 'Первичная регистрация компании', ''),
    (4, 824717, '2025-03-15T12:00:00Z', 101, 'Добавлен новый менеджер', '', ''),
    (5, 824718, '2025-03-20T14:00:00Z', 102, 'Обновлено количество кресел', '', '2 → 3'),
    (6, 824719, '2025-03-25T16:30:00Z', 103, 'Создан филиал', 'Открытие нового барбершопа', ''),
    (7, 824720, '2025-04-02T11:00:00Z', 104, 'Добавлены новые кресла', '', '4 → 6')
ON CONFLICT (id) DO NOTHING;

-- Вставка сотрудников для клиентов
INSERT INTO employees (id, client_id, name, avatar_url) VALUES
    (104, 824716, 'Анна Сидорова', 'https://example.com/avatar/anna.jpg'),
    (105, 824716, 'Пётр Петров', 'https://example.com/avatar/petr.jpg'),
    (106, 824717, 'Елена Кузнецова', 'https://example.com/avatar/elena.jpg'),
    (107, 824717, 'Сергей Новиков', 'https://example.com/avatar/sergey.jpg'),
    (108, 824718, 'Алексей Морозов', 'https://example.com/avatar/alexey.jpg'),
    (109, 824719, 'Мария Волкова', 'https://example.com/avatar/maria.jpg'),
    (110, 824720, 'Николай Соколов', 'https://example.com/avatar/nikolay.jpg')
ON CONFLICT (id) DO NOTHING;

-- Вставка тестовых заказов
INSERT INTO orders (id, client_id, status, total_amount) VALUES
    (1, 824716, 'completed', 5000.00),
    (2, 824716, 'pending', 3500.00),
    (3, 824717, 'completed', 7200.00),
    (4, 824718, 'completed', 4500.00),
    (5, 824719, 'pending', 6000.00)
ON CONFLICT (id) DO NOTHING;

-- Вставка тестовых визитов
INSERT INTO visits (id, client_id, master_id, visit_date, status) VALUES
    (1, 824716, 101, '2025-04-10T14:00:00Z', 'scheduled'),
    (2, 824716, 102, '2025-04-11T16:00:00Z', 'completed'),
    (3, 824717, 104, '2025-04-12T11:00:00Z', 'scheduled'),
    (4, 824718, 105, '2025-04-13T15:30:00Z', 'completed'),
    (5, 824719, 106, '2025-04-14T10:00:00Z', 'scheduled'),
    (6, 824720, 107, '2025-04-15T17:00:00Z', 'completed')
ON CONFLICT (id) DO NOTHING;

-- Сброс последовательностей для ID
SELECT setval('salons_id_seq', (SELECT MAX(id) FROM salons));
SELECT setval('masters_id_seq', (SELECT MAX(id) FROM masters));
SELECT setval('users_id_seq', (SELECT MAX(id) FROM users));
SELECT setval('clients_id_seq', (SELECT MAX(id) FROM clients));
SELECT setval('events_id_seq', (SELECT MAX(id) FROM events));
SELECT setval('employees_id_seq', (SELECT MAX(id) FROM employees));
SELECT setval('orders_id_seq', (SELECT MAX(id) FROM orders));
SELECT setval('visits_id_seq', (SELECT MAX(id) FROM visits));
