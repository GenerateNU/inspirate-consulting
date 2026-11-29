-- emails are matched case-insensitively; old rows may still hold the placeholder email, which never matches
SELECT u.id, u.name, u.supabase_id, u.pfp_key, u.reset_time, u.email, u.expires_at
FROM users u
WHERE lower(u.email) = lower($1)
  AND u.email <> 'useremail@placeholder.invalid';
