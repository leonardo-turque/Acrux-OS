# Acrux OS Facial API

Serviço interno FastAPI para detecção, cadastro e verificação facial usando DeepFace.

## Desenvolvimento

O fluxo principal é iniciado pela raiz do projeto:

```bash
go run dev.go
```

O launcher builda uma imagem com `python:3.11-slim` e inicia o serviço via Podman:

```bash
podman build -t acrux-os-facial-service ./facial-service
podman run --rm --name acrux_os_facial_service --env-file .env -p 127.0.0.1:8090:8090 -v acrux_os_deepface_weights:/home/acrux/.deepface acrux-os-facial-service
```

Não instale DeepFace no Python do sistema. Se o host estiver em Python 3.13 ou 3.14, o TensorFlow pode não ter wheel compatível; por isso o serviço facial roda em container Python 3.11.

## Segurança

- Escuta em `127.0.0.1` por padrão.
- Exige `X-Internal-Secret` com `FACIAL_API_SECRET`.
- Não salva imagem crua.
- Não registra imagem, base64 ou embedding completo em log.
- Não usa API externa.
- Roda como usuário não-root dentro do container.

## Logs de inicialização

Durante o warmup, o serviço registra a configuração do modelo. Ao ficar pronto, registra de forma destacada:

```text
[ACRUX FACIAL] Serviço facial iniciado com sucesso.
[ACRUX FACIAL] Porta: 8090
[ACRUX FACIAL] Status: pronto para receber requisições.
```

Falhas de warmup também usam o prefixo `[ACRUX FACIAL]`. Access logs repetitivos de `/health` e `/ready` ficam desativados; as demais requisições registram request ID, método, rota, status e duração sem payload sensível.

## Modelo

Padrão local:

- Modelo: `ArcFace`
- Detector: `retinaface`
- Fallback documentado: `opencv`
- Métrica: `cosine`
- Threshold: `FACIAL_VERIFY_THRESHOLD=0.68`

`retinaface` prioriza precisão, mas é mais pesado. Se o ambiente local não suportar, defina `FACIAL_DETECTOR_BACKEND=opencv` ou `FACIAL_FALLBACK_DETECTOR_BACKEND=opencv` no `.env`.
