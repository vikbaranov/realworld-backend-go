ALTER TABLE article_comment DROP COLUMN id;

ALTER TABLE article_comment ADD COLUMN id UUID CONSTRAINT article_comment_pk PRIMARY KEY DEFAULT gen_random_uuid ();
