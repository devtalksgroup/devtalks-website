-- +goose Up
ALTER TABLE sms_settings ADD COLUMN otp_template TEXT NOT NULL DEFAULT '';
ALTER TABLE sms_settings ADD COLUMN otp_parameter TEXT NOT NULL DEFAULT 'Code';
-- +goose Down
ALTER TABLE sms_settings DROP COLUMN otp_parameter;
ALTER TABLE sms_settings DROP COLUMN otp_template;
