DROP TRIGGER IF EXISTS after_insert_votes_trigger ON votes;

DROP FUNCTION IF EXISTS count_total_votes_after_insert();

DROP TRIGGER IF EXISTS after_insert_candidates_trigger ON candidates;

DROP FUNCTION IF EXISTS create_votes_summary_after_insert();
