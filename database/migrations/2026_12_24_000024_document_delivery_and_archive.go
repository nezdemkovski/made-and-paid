package migrations

import (
	"context"

	"go.laravel.com/db"
)

func documentDeliveryAndArchive(ctx context.Context) error {
	_, err := db.Exec(ctx, `
alter table contacts add column invoice_email_format text;

alter table email_messages add column sender_membership_id bigint, add column attachment_format text not null default '';

alter table email_messages add column retry_attachments jsonb;
 create table document_archive (
 id bigint generated always as identity primary key,
 account_id bigint not null references accounts(id) on delete restrict,
 invoice_id bigint, message_id bigint, file_id bigint,
 kind text not null, filename text, content_type text, payload bytea, source_hash bytea, unique(account_id,invoice_id,source_hash,filename),
 metadata jsonb not null default '{}', transaction_id bigint not null default txid_current(), recorded_at timestamptz not null default clock_timestamp(),
 unique(account_id,message_id,kind), unique(account_id,file_id,kind)
 );
 create index document_archive_account on document_archive(account_id,id);
 create table document_retention (
 id bigint generated always as identity primary key, account_id bigint not null,
 decision text not null check (decision in ('hold','release','dispose')),
 through_id bigint, reason text not null check (length(trim(reason))>0),
 operator_name text not null default session_user, transaction_id bigint not null default txid_current(), recorded_at timestamptz not null default clock_timestamp()
 );
 create index document_retention_account on document_retention(account_id,id desc);
 create function guard_document_archive() returns trigger language plpgsql as $$
 begin
   if tg_op='DELETE' and tg_table_name='document_archive' then
     if old.recorded_at < (date_trunc('year',current_timestamp at time zone 'Europe/Berlin') - interval '8 years') at time zone 'Europe/Berlin'
       and coalesce((old.metadata->>'issued_on')::date, (old.recorded_at at time zone 'Europe/Berlin')::date) < (date_trunc('year',current_timestamp at time zone 'Europe/Berlin') - interval '8 years')::date
       and exists(select from document_retention where account_id=old.account_id and decision='dispose' and through_id>=old.id and transaction_id=txid_current() and recorded_at>=transaction_timestamp())
       and (select decision from document_retention where account_id=old.account_id and decision<>'dispose' order by id desc limit 1) is distinct from 'hold'
     then return old; end if;
   end if;
   raise exception 'Protected document archive' using errcode='23514';
 end $$;
 create trigger immutable_records before update or delete on document_archive for each row execute function guard_document_archive();
 create trigger immutable_decisions before update or delete on document_retention for each row execute function guard_document_archive();
 create trigger protect_archive before truncate on document_archive for each statement execute function guard_document_archive();
 create trigger protect_decisions before truncate on document_retention for each statement execute function guard_document_archive();
 create function archive_invoice_version() returns trigger language plpgsql as $$
 declare
   doc invoices;
   action text;
 begin
   if tg_op='DELETE' then
     if not exists(select from accounts where id=old.account_id) then return null; end if;
     doc:=old; action:='removed';
   elsif tg_op='INSERT' or old.draft then doc:=new; action:='issued';
   else doc:=new; action:='changed';
   end if;
   if doc.draft or doc.supplier->>'country' is distinct from 'DE' then return null; end if;
   if action='changed' and (to_jsonb(old)-array['updated_at','viewed_at','edit_version'])=(to_jsonb(new)-array['updated_at','viewed_at','edit_version']) then return null; end if;
   insert into document_archive(account_id,invoice_id,kind,metadata)
     values(doc.account_id,doc.id,action,to_jsonb(doc)-array['token','draft_key','edit_version','private_note']);
   return null;
 end $$;
 create trigger invoice_versions after insert or update or delete on invoices for each row execute function archive_invoice_version();
 insert into document_archive(account_id,invoice_id,kind,metadata)
   select account_id,id,'baseline',to_jsonb(i)-array['token','draft_key','edit_version','private_note'] from invoices i where not draft and supplier->>'country'='DE';
 create function archive_expense_link() returns trigger language plpgsql as $$
 begin
   if exists(select from companies where account_id=new.account_id and country='DE') then
     insert into document_archive(account_id,kind,metadata) values(new.account_id,'expense_link',
       jsonb_build_object('file_id',new.id,'expense_id',new.expense_id,'previous_expense_id',case when tg_op='UPDATE' then old.expense_id end));
   end if;
   return null;
 end $$;
 create trigger expense_attachment after insert on files for each row when (new.expense_id is not null) execute function archive_expense_link();
 create trigger expense_reattachment after update of expense_id on files for each row when (new.expense_id is distinct from old.expense_id) execute function archive_expense_link();
 create function archive_invoice_event() returns trigger language plpgsql as $$
 begin
   if exists(select from invoices where id=new.invoice_id and account_id=new.account_id and not draft and supplier->>'country'='DE') then
     insert into document_archive(account_id,invoice_id,kind,metadata) values(new.account_id,new.invoice_id,'event',to_jsonb(new));
   end if;
   return null;
 end $$;
 create trigger invoice_event_history after insert on events for each row when (new.invoice_id is not null) execute function archive_invoice_event();

alter table contacts add column federal_recipient boolean not null default false, add column federal_references_required boolean not null default false, add column pdf_consent boolean not null default false;

alter table report_settings add column business_start_year smallint check (business_start_year between 1800 and 2100);

alter table expenses add column eu_purchase text not null default '';

alter table email_messages add column pdf_consent boolean not null default false, add column pdf_basis text not null default '';

alter table expense_generators add column eu_purchase text not null default '';

alter table email_messages add column ozg_re boolean not null default false;

create unique index email_messages_ozg_re_active on email_messages(account_id, invoice_id) where ozg_re and status in ('scheduled','sent');

alter table email_settings add column ozg_re_address text;

alter table invoice_payments add column rate_provider text, add column rate_published_on date, add column units_per_euro numeric;
 alter table expense_payments add column rate_provider text, add column rate_published_on date, add column units_per_euro numeric;

create table datev_accounts(
 account_id bigint not null references accounts(id) on delete cascade,
 contact_id bigint not null,
 ordinal bigint not null,
 primary key(account_id,contact_id),
 unique(account_id,ordinal)
 );
 create function allocate_datev_account() returns trigger language plpgsql as $$
 begin
   if exists(select from companies where account_id=new.account_id and country='DE') then
     perform pg_advisory_xact_lock(hashtextextended('datev:' || new.account_id,0));
     insert into datev_accounts(account_id,contact_id,ordinal)
     select new.account_id,new.id,coalesce(max(ordinal),0)+1 from datev_accounts where account_id=new.account_id;
   end if;
   return null;
 end $$;
 create trigger datev_account after insert on contacts for each row execute function allocate_datev_account();
 insert into datev_accounts(account_id,contact_id,ordinal)
 select c.account_id,c.id,row_number() over(partition by c.account_id order by c.id)
 from contacts c join companies s on s.account_id=c.account_id where s.country='DE';
`)
	return err
}
