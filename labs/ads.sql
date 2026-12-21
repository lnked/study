-- Run with psql -X -v ON_ERROR_STOP=1. This transaction touches only a temporary table.
BEGIN;
CREATE TEMP TABLE lab_ads (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    title text NOT NULL CHECK (length(btrim(title)) BETWEEN 1 AND 120),
    price integer NOT NULL CHECK (price >= 0)
) ON COMMIT DROP;

INSERT INTO lab_ads (title,price) VALUES ('Стул', 700), ('Лампа', 0), ('Стол', 1200);
UPDATE lab_ads SET price = 650 WHERE id = 1;
DELETE FROM lab_ads WHERE id = 3;
SELECT id,title,price FROM lab_ads ORDER BY price,id;

DO $$
BEGIN
    IF (SELECT count(*) FROM lab_ads) <> 2 OR (SELECT sum(price) FROM lab_ads) <> 650 THEN
        RAISE EXCEPTION 'unexpected list of ads';
    END IF;
    BEGIN
        INSERT INTO lab_ads(title,price) VALUES ('Книга',-1);
        RAISE EXCEPTION 'negative price accepted';
    EXCEPTION WHEN check_violation THEN
        RAISE NOTICE 'negative price rejected';
    END;
END $$;
ROLLBACK;
