CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY,
    -- NOCASE: 'Jonas' ir 'jonas' yra tas pats vartotojas (tik a-z; ą-ž žr. users_username_key)
    username TEXT NOT NULL COLLATE NOCASE UNIQUE CONSTRAINT username_length CHECK (
        length(trim(username)) >= 3
        AND length(username) <= 32
    ),
    password_hash TEXT NOT NULL,
    role TEXT NOT NULL DEFAULT 'player' CHECK (role IN ('player', 'admin')),
    created_at TEXT NOT NULL DEFAULT (datetime('now')) CHECK (created_at IS datetime(created_at))
) STRICT;

-- NOCASE ir lower() keičia tik a-z, todėl lietuviškos raidės keičiamos atskirai:
-- 'Žygis' ir 'žygis' yra tas pats vartotojas. Išraiška tokia pati kaip nameKey faile users.go.
CREATE UNIQUE INDEX IF NOT EXISTS users_username_key ON users(
    replace(replace(replace(replace(replace(replace(replace(replace(replace(lower(username), 'Ą', 'ą'), 'Č', 'č'), 'Ę', 'ę'), 'Ė', 'ė'), 'Į', 'į'), 'Š', 'š'), 'Ų', 'ų'), 'Ū', 'ū'), 'Ž', 'ž')
);

CREATE TABLE IF NOT EXISTS words (
    id INTEGER PRIMARY KEY,
    word TEXT NOT NULL UNIQUE CHECK (
        length(word) = 5
        AND word NOT GLOB '*[^a-ząčęėįšųūž]*'
    ),
    definition TEXT NOT NULL DEFAULT '', -- '' - paaiškinimo nėra (adminas jo neįrašė)
    -- 1 - žodį galima spėti, bet jis niekada neduodamas kaip atsakymas (žr. guesses.txt)
    guess_only INTEGER NOT NULL DEFAULT 0 CHECK (guess_only IN (0, 1))
) STRICT;

-- Sąmoninga denormalizacija: status ir finished_at galima išvesti iš guesses, bet
-- jie saugomi, nes pagal status veikia one_active_game indeksas, aktyvaus žaidimo
-- paieška ir lyderių lentelė (kitaip kaskart reikėtų agreguoti spėjimus).
-- Jie keičiami vieną kartą, toje pačioje transakcijoje kaip paskutinis spėjimas.
CREATE TABLE IF NOT EXISTS games (
    id INTEGER PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    word_id INTEGER NOT NULL REFERENCES words(id),
    status TEXT NOT NULL DEFAULT 'in_progress' CHECK (status IN ('in_progress', 'won', 'lost')),
    started_at TEXT NOT NULL DEFAULT (datetime('now')) CHECK (started_at IS datetime(started_at)),
    finished_at TEXT CHECK (
        finished_at IS datetime(finished_at)
        AND (finished_at IS NULL OR finished_at >= started_at)
    ),
    UNIQUE (user_id, word_id), -- tas pats žodis vartotojui duodamas tik kartą
    CHECK ((status = 'in_progress') = (finished_at IS NULL))
) STRICT;

-- Vienu metu vartotojas gali turėti tik vieną aktyvų žaidimą
CREATE UNIQUE INDEX IF NOT EXISTS one_active_game ON games(user_id) WHERE status = 'in_progress';
CREATE INDEX IF NOT EXISTS games_word ON games(word_id);

-- Sąmoninga denormalizacija: result galima apskaičiuoti iš spėjimo ir atsakymo, bet
-- jis saugomas kaip spėjimo metu žaidėjui parodytas rezultatas. Nesutapti negali:
-- spėjimai nekeičiami, o panaudotų žodžių keisti neleidžia words_in_use trigeris.
CREATE TABLE IF NOT EXISTS guesses (
    id INTEGER PRIMARY KEY,
    game_id INTEGER NOT NULL REFERENCES games(id) ON DELETE CASCADE,
    attempt_no INTEGER NOT NULL CHECK (attempt_no BETWEEN 1 AND 6),
    word_id INTEGER NOT NULL REFERENCES words(id), -- spėtas žodis
    result TEXT NOT NULL CHECK ( -- pvz 'GYBBG' (Green, Yellow, Black)
        length(result) = 5
        AND result NOT GLOB '*[^GYB]*'
    ),
    created_at TEXT NOT NULL DEFAULT (datetime('now')) CHECK (created_at IS datetime(created_at)),
    UNIQUE (game_id, attempt_no),
    UNIQUE (game_id, word_id) -- pakartotinai pateiktas spėjimas neatima bandymo
) STRICT;

CREATE INDEX IF NOT EXISTS guesses_word ON guesses(word_id);

-- Panaudoto žodžio pakeitimas perrašytų senų žaidimų istoriją
CREATE TRIGGER IF NOT EXISTS words_in_use BEFORE UPDATE OF word ON words
WHEN NEW.word <> OLD.word AND (
    EXISTS (SELECT 1 FROM games WHERE word_id = OLD.id)
    OR EXISTS (SELECT 1 FROM guesses WHERE word_id = OLD.id)
)
BEGIN
    SELECT RAISE(ABORT, 'word in use');
END;

-- Vardo simboliai: lietuviškos raidės, skaitmenys ir _ . - (kaip usernameRe faile validate.go).
-- Trigeris, o ne CHECK: pritaikomas esamai DB jos neperkuriant ir neliečiant senų vardų.
CREATE TRIGGER IF NOT EXISTS users_username_insert BEFORE INSERT ON users
WHEN NEW.username GLOB '*[^A-Za-z0-9ĄČĘĖĮŠŲŪŽąčęėįšųūž_.-]*' OR instr(NEW.username, char(0)) > 0
BEGIN
    SELECT RAISE(ABORT, 'username format');
END;

CREATE TRIGGER IF NOT EXISTS users_username_update BEFORE UPDATE OF username ON users
WHEN NEW.username GLOB '*[^A-Za-z0-9ĄČĘĖĮŠŲŪŽąčęėįšųūž_.-]*' OR instr(NEW.username, char(0)) > 0
BEGIN
    SELECT RAISE(ABORT, 'username format');
END;

-- Saugoma tik žetono maiša: nutekėjus DB, prisijungti su ja nepavyktų
CREATE TABLE IF NOT EXISTS sessions (
    token_hash TEXT NOT NULL PRIMARY KEY CHECK (length(token_hash) = 64),
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TEXT NOT NULL DEFAULT (datetime('now')) CHECK (created_at IS datetime(created_at)),
    expires_at TEXT NOT NULL CHECK (
        expires_at IS datetime(expires_at)
        AND expires_at > created_at
    )
) STRICT;

CREATE INDEX IF NOT EXISTS sessions_user ON sessions(user_id);
