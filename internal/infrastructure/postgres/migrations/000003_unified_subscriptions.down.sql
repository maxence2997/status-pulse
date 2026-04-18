-- Re-add notify_emails to services and domains
ALTER TABLE services ADD COLUMN notify_emails TEXT[] NOT NULL DEFAULT '{}';
ALTER TABLE domains ADD COLUMN notify_emails TEXT[] NOT NULL DEFAULT '{}';

-- Re-add service_id column from entity_type/entity_id
ALTER TABLE notification_subscriptions ADD COLUMN service_id UUID;

-- Migrate data back (only service subscriptions)
UPDATE notification_subscriptions SET service_id = entity_id WHERE entity_type = 'service';

-- Delete non-service subscriptions (they had no equivalent before)
DELETE FROM notification_subscriptions WHERE entity_type != 'service';

-- Make service_id NOT NULL
ALTER TABLE notification_subscriptions ALTER COLUMN service_id SET NOT NULL;

-- Drop new columns and constraints
DROP INDEX IF EXISTS idx_notification_subscriptions_entity;
ALTER TABLE notification_subscriptions DROP CONSTRAINT IF EXISTS notification_subscriptions_unique;
ALTER TABLE notification_subscriptions DROP COLUMN entity_type;
ALTER TABLE notification_subscriptions DROP COLUMN entity_id;

-- Re-add old unique constraint
ALTER TABLE notification_subscriptions ADD CONSTRAINT notification_subscriptions_user_email_service_id_channel_key UNIQUE(user_email, service_id, channel);
