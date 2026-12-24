# Czech self-employment income tax and insurance

> **Historical snapshot.** The narrative predates the [scenario corrections](reviews.md#scenario-corrections). Status columns reflect the latest review. Use the [current register](README.md#all-rules) for the latest status of each rule.

[Calculation map](README.md) · [Implementation and related tests](tax.md) · [Czech review](cz.md)

Reviewed on 23 December 2026 against `c569ad6`. Amounts are CZK. Each status covers the specific operation and assumptions in its row. Verified means the formula agrees with the cited rule for those inputs. The [audit](audit.md) identifies direct Go checks alongside the source review. The 2027 conclusions use the published rules available on the review date. Recheck amendments before filing.

## Two cases where a user can get a wrong balance

**TAX-20 · Monthly flat-rate payments.** Under [Income Taxes Act § 38lk(1–6)](https://www.zakonyprolidi.cz/cs/1992-586#p38lk), a single monthly payment covers income tax, pension and health insurance, normally by the 20th. The first payment on starting a business can fall due the following month. Take a continuing first-band business in January and February 2025. Two [payments of 8,716](https://financnisprava.gov.cz/cs/dane/dane/dan-z-prijmu/pausalni-dan/informace-k-institutu-pausalni-dane-pro-rok) cover 200 of income tax. The app accrues 200 but can record zero for those two months, leaving a spurious 200 balance.

1. [Country settings](../../support/tax/countries/cz/cz.go#L184) supply [March, June, September and December](../../support/tax/countries/cz/incometax/schedule.go#L90) for every accounting method.
2. [The form](../../resources/js/features/countries/cz/income-tax/components/advances-form.tsx#L304) hides the income tax field in the other eight months. [Saving](../../actions/taxes.go#L252) replaces even explicitly submitted amounts for those months with zero.
3. [The estimator](../../support/tax/countries/cz/incometax/incometax.go#L88) accrues all three components each month. [The existing feature test](../../tests/feature/taxes_test.go#L137) checks the amount due without submitting monthly payments. A regression test should save those two payments, reopen the form and check paid = 200 and balance = 0. Check the ordinary quarterly case separately.

**TAX-14 · Full month of sickness benefit.** Take a main-activity business in 2026 with zero profit, active all year and entitled to self-employed sickness benefit throughout February. [Health Insurance Contributions Act § 3a(4)(b)](https://www.zakonyprolidi.cz/cs/1992-592#p3a) reduces the minimum by a month. Expected annual contribution = ceil(11 × 24,483.50 × 13.5%) = **36,358**. [The counter](../../support/tax/countries/cz/incometax/insurance.go#L13) still counts 12 health months when only `InsuredLeave` is set. [The contribution](../../support/tax/countries/cz/incometax/insurance.go#L65) becomes **39,664**, an excess of **3,306**. Also check [health prefill](../../resources/js/features/countries/cz/income-tax/components/advances-form.tsx#L247). A partial month does not qualify for this reduction.

## Period and source conventions

The Income Taxes Act (ITA) is 586/1992 Sb., the social contributions act (SOC) is 589/1992 Sb. and the health contributions act (HI) is 592/1992 Sb. Section links use consolidated legislation. Agency guidance and year-specific tables establish the dated inputs. The [application schedule](../../support/tax/countries/cz/incometax/constants.go#L64) stores the values directly.

| Year | Average wage W | Independent check |
|---|---:|---|
| 2025 | 46,557 | [ČSSZ table](https://www.cssz.gov.cz/documents/20143/2860132/OSV%C4%8C24%2BTabulka%2Bminim.pdf/d51268cf-77a9-4b9c-26ee-26f6a865d948) lists the wage, participation threshold and minimums. |
| 2026 | 48,967 | [ČSSZ calculation instructions](https://www.cssz.gov.cz/documents/20143/3378110/OSVC26%2BZad%C3%A1n%C3%AD%2Bpro%2Bprogram%C3%A1tory.pdf/06e942bc-e09d-486a-5e66-6af5525162f3) give a ceiling of 2,350,416. Dividing by 48 gives W. |
| 2027 | 51,663 | [Regulation 177/2026 § 1](https://www.zakonyprolidi.cz/cs/2026-177#p1) gives 48,900 × 1.0565 = 51,662.85. Round up for W. Use the unrounded product for the participation threshold. |

## Income and deductions

| ID | Calculation | Current status |
|---|---|---|
| [TAX-01](countries/cz/income-tax/TAX-01-income-tax-estimate-period.md) | Income tax estimate period | Product |
| [TAX-02](countries/cz/income-tax/TAX-02-income-and-expense-recognition.md) | Income and expense recognition | Verified |
| [TAX-03](countries/cz/income-tax/TAX-03-percentage-expense-allowance.md) | Percentage expense allowance | Verified |
| [TAX-04](countries/cz/income-tax/TAX-04-saved-deduction-amounts.md) | Saved deduction amounts | Product |
| [TAX-05](countries/cz/income-tax/TAX-05-gift-deduction-threshold.md) | Gift deduction threshold | Verified |
| [TAX-06](countries/cz/income-tax/TAX-06-housing-loan-interest.md) | Housing loan interest | Verified |
| [TAX-07](countries/cz/income-tax/TAX-07-retirement-and-care-deductions.md) | Retirement and care deductions | Verified |
| [TAX-08](countries/cz/income-tax/TAX-08-taxable-base-rounding.md) | Taxable base rounding | Verified |
| [TAX-09](countries/cz/income-tax/TAX-09-progressive-personal-income-tax.md) | Progressive personal income tax | Verified |
| [TAX-10](countries/cz/income-tax/TAX-10-personal-and-spouse-credits.md) | Personal, spouse and EET credits | Verified |
| [TAX-11](countries/cz/income-tax/TAX-11-child-credits-and-bonus.md) | Child credits and bonus | Verified |

## Insurance and payments

| ID | Calculation | Current status |
|---|---|---|
| [TAX-12](countries/cz/income-tax/TAX-12-minimum-insurance-advances.md) | Minimum insurance advances | Verified |
| [TAX-13](countries/cz/income-tax/TAX-13-social-advance-schedule.md) | Social advance schedule | Verified |
| [TAX-14](countries/cz/income-tax/TAX-14-insurance-month-counts.md) | Insurance month counts | Verified |
| [TAX-15](countries/cz/income-tax/TAX-15-secondary-activity-participation.md) | Secondary activity participation | Verified |
| [TAX-16](countries/cz/income-tax/TAX-16-social-insurance-contribution.md) | Social insurance contribution | Verified |
| [TAX-17](countries/cz/income-tax/TAX-17-health-insurance-contribution.md) | Health insurance contribution | Verified |
| [TAX-18](countries/cz/income-tax/TAX-18-flat-tax-installments.md) | Flat-tax installments | Verified |
| [TAX-19](countries/cz/income-tax/TAX-19-eet-off-surcharge.md) | EET OFF surcharge | Verified |
| [TAX-20](countries/cz/income-tax/TAX-20-income-tax-advance-entry.md) | Income tax advance entry | Verified |
| [TAX-21](countries/cz/income-tax/TAX-21-advances-paid-to-date.md) | Advances paid to date | Product |
| [TAX-22](countries/cz/income-tax/TAX-22-current-balance-and-annual-shortfall.md) | Current balance and annual shortfall | Product |

## Mixed expense rates, 24 December 2026

For the supported 2025–27 estimates, [TAX-03](countries/cz/income-tax/TAX-03-percentage-expense-allowance.md) keeps the category rates and limits under [Income Taxes Act § 7(7)](https://www.zakonyprolidi.cz/cs/1992-586#p7) and the [Financial Administration guidance](https://financnisprava.gov.cz/cs/dane/dane/dan-z-prijmu/fyzicke-osoby/podnikatel-osvc). The change preserves fractions when the application projects annual category shares onto current receipts. The 80% category reaches its CZK 1,600,000 cap at CZK 2,000,000 of allocated receipts even with a very large annual weight.
