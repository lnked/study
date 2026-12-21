-- Freeze credit earned under the lesson-only rules of course 1.3.0.
-- Re-running startup must never grant credit for newly completed lessons.
DO $$
BEGIN
    IF to_regclass('study_assessments') IS NOT NULL THEN
        RETURN;
    END IF;

    CREATE TABLE study_assessments (
        account_id bigint NOT NULL REFERENCES study_accounts(id) ON DELETE CASCADE,
        stage_id text NOT NULL,
        tasks jsonb NOT NULL DEFAULT '{}',
        passed boolean NOT NULL DEFAULT false,
        legacy boolean NOT NULL DEFAULT false CHECK (NOT legacy OR passed),
        PRIMARY KEY (account_id, stage_id)
    );

    INSERT INTO study_assessments (account_id, stage_id, passed, legacy)
    SELECT p.account_id, required.stage_id, true, true
    FROM (VALUES
        ('intro', ARRAY['print-line', 'print-order']),
        ('types', ARRAY['declare']),
        ('conditions', ARRAY['compare']),
        ('loops', ARRAY['loop-sum'])
    ) AS required(stage_id, lessons)
    JOIN study_progress p ON p.lesson_id = ANY(required.lessons) AND p.completed
    GROUP BY p.account_id, required.stage_id, required.lessons
    HAVING count(*) = cardinality(required.lessons);
END $$;
