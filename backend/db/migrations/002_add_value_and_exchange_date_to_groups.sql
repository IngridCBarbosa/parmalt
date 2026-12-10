-- Secret Santa: suggested gift value and exchange date on the group.
--
-- Both come from the screens: "Monte o grupo" asks for a suggested value
-- (R$ 30 / R$ 50 / R$ 100 / Livre) and for the day of the exchange, and the
-- join and result screens show them back to everybody in the group.
--
-- Both are optional. NULL in suggested_value_cents is the "Livre" chip, and
-- NULL in exchange_date is a group whose day is not set yet.
--
-- The value is kept in cents, as an integer: money never goes through a
-- floating point number, so no rounding error can ever show up. R$ 50,00 is
-- stored as 5000.
--
-- Safe to re-run (IF NOT EXISTS), like every migration here.
ALTER TABLE groups
    ADD COLUMN IF NOT EXISTS suggested_value_cents INTEGER
        CHECK (suggested_value_cents > 0),
    ADD COLUMN IF NOT EXISTS exchange_date DATE;
