# Cyber Dashboard

## Made with:

- **Back-end**: Go 
- **Front-end**: Svelte


## Run:

```
docker build -t cyber-frontend ./frontend
```


```
docker build -t cyber-backend ./backend
```

```
docker compose up --build -d
```
- usar `--build` caso se pretenda dar rebuild às imagens

Open: `http://localhost:5173`

## Stop containers:

```
docker compose down
```
