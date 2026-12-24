package reportquery

func previousPayments(documentID, amount string) string {
	return `coalesce(sum(` + amount + `) over (
		partition by p.` + documentID + ` order by p.paid_on, p.id
		rows between unbounded preceding and 1 preceding), 0)`
}
