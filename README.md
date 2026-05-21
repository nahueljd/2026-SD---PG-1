# Servidor de Broadcast Concurrente

Proyecto base para la Clase sobre Sockets de Sistemas Distribuidos.

## Integrantes

- Diaz, Jose Nahuel

## Ejecución

### Local

```bash
# Terminal 1: servidor
go run ./cmd/servidor

# Terminal 2: cliente
go run ./cmd/cliente
```

### Docker Compose

```bash
docker-compose up --build
```

## Requisitos completados

- [x] Servidor TCP concurrente
- [x] Protocolo JSON
- [x] Registro de clientes con sync.RWMutex
- [x] Broadcast a todos los clientes
- [x] Cliente interactivo (stdin + recepción paralela)
- [x] Docker + docker-compose
- [ ] Bonus: descubrimiento UDP

## Captura de ejecución

### 1. Ejecutando Docker Compose

Ejecutando el comando:

```bash
sudo docker compose up --build
```

![Docker Compose](img/01.png)

---

### 2. Verificando los contenedores activos

Visualización de los contenedores en ejecución.

![Contenedores](img/02.png)

---

### 3. Conectando clientes al servidor

Conexión de múltiples clientes al servidor TCP concurrente.

![Clientes conectados](img/03.png)

![Clientes conectados](img/04.png)

![Clientes conectados](img/05.png)

![Clientes conectados](img/06.png)

---

### 4. Logs del servidor

Visualización de logs generados por el servidor.

![Logs servidor](img/07.png)

![Logs servidor](img/08.png)

![Logs servidor](img/09.png)

---


