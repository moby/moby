# termux-compose — Docker Compose mínimo para Android/Termux (sem root)

Objetivo: rodar apps do Umbrel sem alterar o código do Umbrel, trocando só o
`docker compose` por este programa. Execução por **PRoot**: troca o diretório
raiz, mas **não isola** processos, rede nem memória.

## Peças
| Pacote | Função |
|---|---|
| `oci` (já existia) | baixa imagens, confere hash, extrai camadas com proteção contra path traversal |
| `compose` | lê `docker-compose.yml`, mescla vários `-f`, ordena dependências, classifica cada serviço (NATIVE / ADAPT / EMULATE), gera o YAML de `config` |
| `runner` | camadas → rootfs; monta a linha do PRoot (volumes, env, entrypoint, fake root, qemu-user para x86); detecta flags do PRoot instalado |
| `svc` | supervisor: inicia em ordem, para em ordem inversa, reinicia por política, logs por serviço |
| `cmd/termux-compose` | CLI: `config`, `config --images`, `check`, `up`, `down`, `ps` (aceita flags antes do subcomando, como o `docker compose`) |
| `scripts/docker` | `docker compose ...`, `docker pull`, `docker info` mapeados para as peças acima |

## Instalar e rodar no Termux (comandos curtos)
```
sh platforms/android-termux/scripts/install.sh
sh platforms/android-termux/scripts/demo.sh
```
Parar: `termux-compose down -p NOME`. Estado em `~/.termux-engine`.

## Como cada serviço é tratado
- **NATIVE**: roda por PRoot como está.
- **ADAPT**: roda com ajustes e avisos (`cap_add` ignorado, `network_mode: host` = rede do celular, porta < 1024 avisada, chaves de compose não implementadas listadas).
- **EMULATE**: precisa de kernel real (`privileged`, `devices`, `docker.sock`) ou de x86. x86 roda por `qemu-user` se existir `qemu-x86_64`. O resto é **recusado com mensagem** (`SKIP ... NOT SUPPORTED YET`); a camada de VM (QEMU + Docker real) **ainda não existe**.

## Relatório de compatibilidade

### PASSOU (Linux x86_64, `go test -race`; NÃO é teste no Android)
- compose: interpolação `${V:-x}`, ordem por dependência, ciclo e dependência inexistente dão erro, mesclagem de arquivos, `app_proxy` só-configuração, YAML de `config`, classificação em camadas, 8 composes reais de teste do Umbrel.
- svc: iniciar/parar, logs, reinício `on-failure`, sem reinício com `no`, SIGKILL em processo teimoso, parada em ordem inversa, comando inválido.
- runner: volumes (nomeados e absolutos), entrypoint/cmd, env, linha do PRoot, **ponta a ponta com PRoot real** (camada → rootfs → PRoot → supervisor → volume persistido + env + log).
- termux-compose: `check`, `config` e `config --images` com flags estilo docker, `up` com serviço real, `ps`, `down`, serviço `privileged` recusado.
- oci, engine, compat (já existiam): testes unitários passam.
- Compilação `android/arm64` e `linux/arm64` dos 4 binários.

### FALHOU durante o desenvolvimento (e foi corrigido)
- PRoot 5.1.0 não conhece `--kill-on-exit`/`--link2symlink` → agora detectado em tempo de execução.
- `engine.Get` devolvia ponteiro interno (race de dados) → agora devolve cópia.
- `down` esperava processo zumbi → agora zumbi conta como parado.

### NÃO SUPORTADO PELO ANDROID (sem root)
- Isolamento real (namespaces, cgroups), limites de CPU/memória, rede isolada entre apps.
- Mapear porta do host diferente da do app (PRoot compartilha a rede): `8080:80` não vira nada; o app escuta onde estiver configurado. Portas < 1024 não abrem.
- Volume somente-leitura (`:ro`) **não é imposto** (o PRoot não tem bind ro).

### NÃO TESTADO NO DISPOSITIVO REAL (S23+)
- Tudo acima rodando no Termux. Riscos conhecidos: resolução de DNS de binário Go no Android; versão do PRoot do Termux; encerramento de processos em segundo plano pelo Android; pull real do Docker Hub (sem acesso de registry no ambiente de desenvolvimento — só testado contra registry falso).
- Rodar o `umbreld` (Node) e instalar apps da loja do Umbrel.

### AINDA NÃO IMPLEMENTADO (ordem sugerida)
1. **Socket compatível com a API do Docker** (o umbreld usa dockerode: `listContainers`, `getContainer`, `getImage`, `listImages`, `pull`). O `engine` tem parte da API mas não está ligado ao `termux-compose`.
2. Camada de VM (QEMU + Alpine + Docker real) para os serviços EMULATE.
3. Espera por `depends_on: condition` e `healthcheck` (hoje só ordem de início).
4. Encaminhador TCP em espaço de usuário para remapear portas.
5. Testes de memória e de bateria no aparelho.
