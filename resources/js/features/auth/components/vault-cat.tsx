import { Cat } from "@/components/layout/cats";

export function VaultCat() {
  return (
    <div className="vault-cat" aria-hidden="true">
      <img className="cat-eyes" src={Cat.Vault} alt="" draggable={false} />
      <img className="cat-blink" src={Cat.VaultClosed} alt="" draggable={false} />
    </div>
  );
}
