-- Database: DBName

-- DROP DATABASE IF EXISTS "DBName";

CREATE DATABASE %s -- DBName gets from env and put there
    WITH
    OWNER = postgres
    ENCODING = 'UTF8'
    TABLESPACE = pg_default
    CONNECTION LIMIT = -1
    IS_TEMPLATE = False;