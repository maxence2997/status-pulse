-- Add entity_type and entity_id columns, migrate existing data
ALTER TABLE notification_subscriptions ADD COLUMN entity_type TEXT;
ALTER TABLE notification_subscriptions ADD COLUMN entity_id UUID;

-- Migrate existing service_id data
UPDATE notification_subscriptions SET entity_type = 'service', entity_id = service_id;

-- Make new columns NOT NULL after migration
ALTER TABLE notification_subscriptions ALTER COLUMN entity_type SET NOT NULL;
ALTER TABLE notification_subscriptions ALTER COLUMN entity_id SET NOT NULL;

-- Drop old column and constraints
ALTER TABLE notification_subscriptions DROP CONSTRAINT IF EXISTS notification_subscriptions_user_email_service_id_channel_key;
ALTER TABLE notification_subscriptions DROP COLUMN service_id;

-- Add new unique constraint and indexes
ALTER TABLE notification_subscriptions ADD CONSTRAINT notification_subscriptions_unique UNIQUE(user_email, entity_type, entity_id, channel);
CREATE INDEX idx_notification_subscriptions_entity ON notification_subscriptions(entity_type, entity_id);

-- Drop notify_emails from services and domains tables
ALTER TABLE services DROP COLUMN notify_emails;
ALTER TABLE domains DROP COLUMN notify_emails;
