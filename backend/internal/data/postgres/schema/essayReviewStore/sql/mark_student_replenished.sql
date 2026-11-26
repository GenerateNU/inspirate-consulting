UPDATE public.student
SET review_balance_replenished_at = NOW(), updated_at = NOW()
WHERE id = $1
