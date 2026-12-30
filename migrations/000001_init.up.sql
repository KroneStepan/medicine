create table schedules (
    id serial primary key,
    user_id int not null,
    medication_name varchar(100) not null,
    interval_minutes int not null,
    started_date date not null default now(),
    duration_days int check (duration_days > 0),
    created_at timestamptz not null default now()
);

insert into schedules (user_id, medication_name, interval_minutes, started_date, duration_days) values
(1, 'Витамин Д3', 240, '2026-12-30', null),
(1, 'Магний', 1440, '2026-12-30', null),
(1, 'Креатин', 1440, '2026-12-30', null),
(2, 'Парацетамол', 480, '2026-12-30', 3),
(2, 'Ибупрофен', 60, '2026-12-30', 5);