# Izmaiņu apraksts

## v1.2.0

* dependency update

## v0.3.1

* Use Wallet internal API for pid/mdl/rtu QR Code
* EUPL v1.2 licence added

## v0.3.0

* pievienots `/status` endpoints, kas nodrošina izsniegto atributu sarakstu un to statusus
  
    Nepiesiešamās izmaiņas esošajā servisā

    1. DB versijai jābūt uzstādītai
    2. nepieciešams Hashicorp Vault pievienot `api-portal-selfservice` tiesībās piekļūt pie `edim-public-db-pw` noslēpuma. Pie piekļuves definīcijas pievieno (`videsmape` aizvieto ar vajadzīgo):

        ```sh
        path "secrets/lvrtc/edim/database/videsmape/edim-public-db-pw" {
        capabilities = ["read"]
        }
        ```

    3. Papildina HELM values ar DB slēgumu un noslēpumu. [Paragus pievienots te](./chart/values.yaml) un pievienojam `egressEntriesHosts` `- "*/edim-db-dev.zzdats.lv"`

* Atribūtu izsniegšana tiek nodrošināta caur `/wallet` api

    Nepieciešamās izmaiņas esošajos `helm-charts`

    1. izdzēst sekojošas vērtības:
        FPRIS_API_URL
        QR_API_URL
        RTU_API_URL
        MDL_API_URL
    2. Pievienot `WALLET_API_URL` un norādīt api atrašanās vietu, piem `http://api-wallet.edim-test.svc.cluster.local:8080/wallet`

## v0.2.0

* Piekļuvei `api-sender` jāizmanto `system to system` piekļuves tokens (JWT), līdz ar ko HashiCorp Vault jāreģistrē:

    (skatīt `infrastructure` repozitorija `EDIM noslēpumi` 1.1.20. punktu )

    1. `api-portal-selfservice` privātā atslēga
    2. `IDauth` konfigurācija `edim-idauth-clients` jāpapildina ar piekļuvju `scope` un publisko atslēgu.
* Pievienots Personas datu audits
* Loģikas un bibliotēku uzlabojumi

## v0.1.0

Sākotnējā piegāde
