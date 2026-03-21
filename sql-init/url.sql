use url;

create table short_url (
	id bigint primary key,
	url varchar(2048) not null
);