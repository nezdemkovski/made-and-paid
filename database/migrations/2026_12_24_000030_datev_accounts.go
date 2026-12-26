package migrations

import (
	"context"

	"go.laravel.com/db"
)

func datevAccounts(ctx context.Context) error {
	_, err := db.Exec(ctx, `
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
