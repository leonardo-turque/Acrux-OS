package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

type envDefault struct {
	key   string
	value string
}

type commandSpec struct {
	name string
	args []string
}

type containerRuntime struct {
	name    string
	command commandSpec
}

type postgresTarget struct {
	host        string
	port        string
	database    string
	user        string
	password    string
	sslMode     string
	databaseURL string
	container   string
	volume      string
}

const (
	postgresContainerName       = "acrux_os_postgres"
	postgresVolumeName          = "acrux_os_postgres_data"
	legacyPostgresContainerName = "acrux_legacy_postgres"
	legacyPostgresVolumeName    = "acrux_legacy_postgres_data"
	facialContainerName         = "acrux_os_facial_service"
	launcherPIDFileName         = ".acrux-dev.pid"
)

var knownAcruxContainers = []string{
	"acrux_os_frontend",
	"acrux_os_backend",
	"acrux_os_facial",
	"acrux_os_facial_service",
	"acrux_os_postgres",
	"acrux_os_secrets_init",
	"acrux_legacy_postgres",
}

var envDefaults = []envDefault{
	{key: "FRONTEND_HTTP_PORT", value: "80"},
	{key: "BACKEND_READ_TIMEOUT", value: "30s"},
	{key: "BACKEND_WRITE_TIMEOUT", value: "180s"},
	{key: "BACKEND_IDLE_TIMEOUT", value: "120s"},
	{key: "ADMIN_EMAIL", value: "admin@robocep.com.br"},
	{key: "ADMIN_PASSWORD", value: "admin123"},
	{key: "ADMIN_SESSION_SECRET", value: "dev_admin_session_secret"},
	{key: "COMPOSE_UPLOAD_DIR", value: "/var/lib/acrux-os/uploads"},
	{key: "FACIAL_API_HOST", value: "127.0.0.1"},
	{key: "FACIAL_API_PORT", value: "8090"},
	{key: "FACIAL_API_URL", value: "http://127.0.0.1:8090"},
	{key: "FACIAL_API_SECRET", value: "dev_facial_internal_secret"},
	{key: "FACIAL_API_TIMEOUT", value: "60s"},
	{key: "FACIAL_API_TIMEOUT_SECONDS", value: "60"},
	{key: "FACIAL_API_STARTUP_TIMEOUT_SECONDS", value: "180"},
	{key: "FACIAL_MODEL", value: "ArcFace"},
	{key: "FACIAL_DETECTOR_BACKEND", value: "retinaface"},
	{key: "FACIAL_FALLBACK_DETECTOR_BACKEND", value: "opencv"},
	{key: "FACIAL_DISTANCE_METRIC", value: "cosine"},
	{key: "FACIAL_VERIFY_THRESHOLD", value: "0.68"},
	{key: "FACIAL_MIN_LAPLACIAN_VARIANCE", value: "35"},
	{key: "FACIAL_IDENTIFICATION_THRESHOLD", value: "0.55"},
	{key: "FACIAL_IDENTIFICATION_MARGIN", value: "0.08"},
	{key: "TF_CPP_MIN_LOG_LEVEL", value: "2"},
	{key: "SMTP_HOST", value: ""},
	{key: "SMTP_PORT", value: "587"},
	{key: "SMTP_TIMEOUT", value: "10s"},
	{key: "SMTP_USERNAME", value: ""},
	{key: "SMTP_PASSWORD", value: ""},
	{key: "SMTP_FROM", value: "no-reply@robocep.com.br"},
	{key: "SMTP_FROM_NAME", value: "Acrux OS"},
	{key: "SMTP_TLS_SERVER_NAME", value: ""},
	{key: "SMTP_USE_STARTTLS", value: "true"},
	{key: "SMTP_USE_TLS", value: "false"},
	{key: "EMAIL_DEV_MODE", value: "false"},
	{key: "EMAIL_CODE_TTL_MINUTES", value: "15"},
}

func main() {
	resetDB := flag.Bool("reset-db", false, "apaga o banco de desenvolvimento gerenciado pelo launcher antes de subir os serviços")
	confirmResetDB := flag.Bool("yes-i-know-this-deletes-local-data", false, "confirma reset destrutivo do banco/volume local gerenciado pelo launcher")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "Uso: go run dev.go [--reset-db --yes-i-know-this-deletes-local-data]\n\n")
		fmt.Fprintln(flag.CommandLine.Output(), "Prepara .env, PostgreSQL, Facial API containerizada, backend e frontend do Acrux OS.")
		fmt.Fprintln(flag.CommandLine.Output(), "")
		fmt.Fprintln(flag.CommandLine.Output(), "  --reset-db                               apaga o PostgreSQL local de desenvolvimento antes de reiniciar o sistema")
		fmt.Fprintln(flag.CommandLine.Output(), "  --yes-i-know-this-deletes-local-data     confirmação obrigatória para --reset-db")
	}
	flag.Parse()
	if flag.NArg() > 0 {
		flag.Usage()
		os.Exit(2)
	}
	if *resetDB && !*confirmResetDB {
		exitf("--reset-db é destrutivo e exige --yes-i-know-this-deletes-local-data")
	}

	root, err := os.Getwd()
	if err != nil {
		exitf("nao foi possivel identificar diretorio atual: %v", err)
	}
	if err := ensureProjectRoot(root); err != nil {
		exitf("%v", err)
	}
	if err := ensureEnv(root); err != nil {
		exitf("falha ao preparar .env: %v", err)
	}
	env := withProcessEnv(readEnv(filepath.Join(root, ".env")))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	goCmd, err := findCommand(ctx, "go", "version")
	if err != nil {
		exitf("%v", err)
	}
	logPythonDecision(ctx)
	npmCmd, err := findCommand(ctx, "npm", "--version")
	if err != nil {
		exitf("%v", err)
	}
	containers, err := findContainerRuntime(ctx)
	if err != nil {
		exitf("%v", err)
	}

	if err := stopOldAcruxProcesses(ctx, root, env, containers); err != nil {
		exitf("falha ao encerrar processos antigos: %v", err)
	}
	if err := registerLauncherPID(root); err != nil {
		exitf("falha ao registrar launcher atual: %v", err)
	}
	defer cleanupLauncherPID(root, os.Getpid())

	if *resetDB {
		if err := resetDevDatabase(ctx, env, containers); err != nil {
			exitf("falha ao resetar banco de desenvolvimento: %v", err)
		}
	}
	if err := ensurePostgres(ctx, env, containers); err != nil {
		exitf("%v", err)
	}

	if err := runStepCommand(ctx, "backend", filepath.Join(root, "backend"), goCmd, "mod", "tidy"); err != nil {
		exitf("go mod tidy falhou: %v", err)
	}

	if err := ensureFrontendDependencies(ctx, root, npmCmd); err != nil {
		exitf("dependências do frontend falharam: %v", err)
	}

	if err := buildFacialContainer(ctx, root, containers); err != nil {
		exitf("build do facial-service falhou: %v", err)
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	errCh := make(chan error, 3)
	var wg sync.WaitGroup
	_ = removeContainer(ctx, containers, facialContainerName)
	if err := ensureVolume(ctx, "facial", root, containers, "acrux_os_deepface_weights"); err != nil {
		exitf("falha ao criar volume de modelos DeepFace: %v", err)
	}
	startProcessCommand(runCtx, &wg, errCh, "facial", root, containers.command,
		"run", "--rm",
		"--name", facialContainerName,
		"--env-file", ".env",
		"-p", "127.0.0.1:8090:8090",
		"-v", "acrux_os_deepface_weights:/home/acrux/.deepface",
		"acrux-os-facial-service",
	)

	facialBaseURL := envValue(env, "FACIAL_API_URL", "http://127.0.0.1:8090")
	facialHealthURL := facialBaseURL + "/health"
	if err := waitForHTTP(runCtx, facialHealthURL, 90*time.Second); err != nil {
		cancel()
		wg.Wait()
		_ = removeContainer(context.Background(), containers, facialContainerName)
		exitf("Facial API nao respondeu em %s: %v", facialHealthURL, err)
	}
	startupTimeout := time.Duration(envInt(env, "FACIAL_API_STARTUP_TIMEOUT_SECONDS", 180)) * time.Second
	fmt.Println("[facial] aguardando modelos DeepFace carregarem...")
	if err := waitForHTTP(runCtx, facialBaseURL+"/ready", startupTimeout); err != nil {
		cancel()
		wg.Wait()
		_ = removeContainer(context.Background(), containers, facialContainerName)
		exitf("Facial API nao ficou ready em %s. Na primeira execução, o download dos modelos pode demorar. Erro: %v", startupTimeout, err)
	}

	backendPort := envValue(env, "API_PORT", envValue(env, "BACKEND_PORT", "8080"))
	frontendPort := envValue(env, "FRONTEND_PORT", "5173")
	backendURL := "http://localhost:" + backendPort
	frontendURL := "http://localhost:" + frontendPort

	startProcessCommand(runCtx, &wg, errCh, "backend", filepath.Join(root, "backend"), goCmd, "run", "./cmd/api")
	if err := waitForHTTPOrProcess(runCtx, backendURL+"/health", 45*time.Second, errCh); err != nil {
		cancel()
		wg.Wait()
		_ = removeContainer(context.Background(), containers, facialContainerName)
		exitf("backend não ficou disponível em %s: %v", backendURL, err)
	}

	startProcessCommand(runCtx, &wg, errCh, "frontend", filepath.Join(root, "frontend"), npmCmd, "run", "dev")
	if err := waitForHTTPOrProcess(runCtx, frontendURL, 45*time.Second, errCh); err != nil {
		cancel()
		wg.Wait()
		_ = removeContainer(context.Background(), containers, facialContainerName)
		exitf("frontend não ficou disponível em %s: %v", frontendURL, err)
	}

	fmt.Println("Backend:    " + backendURL)
	fmt.Println("Frontend:   " + frontendURL)
	fmt.Println("Admin/Login: " + frontendURL + "/login")
	fmt.Println("Facial API: " + facialHealthURL)

	select {
	case <-ctx.Done():
		cancel()
	case err := <-errCh:
		cancel()
		if err != nil && !errors.Is(err, context.Canceled) {
			fmt.Fprintf(os.Stderr, "processo encerrado: %v\n", err)
		}
	}

	wg.Wait()
	_ = removeContainer(context.Background(), containers, facialContainerName)
}

func ensureProjectRoot(root string) error {
	for _, dir := range []string{"backend", "frontend", "facial-service"} {
		info, err := os.Stat(filepath.Join(root, dir))
		if err != nil {
			return fmt.Errorf("execute este comando na raiz do projeto: pasta %s nao encontrada", dir)
		}
		if !info.IsDir() {
			return fmt.Errorf("%s existe, mas nao e uma pasta", dir)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "facial-service", "Containerfile")); err != nil {
		return fmt.Errorf("facial-service/Containerfile nao encontrado")
	}
	return nil
}

func ensureEnv(root string) error {
	envPath := filepath.Join(root, ".env")
	examplePath := filepath.Join(root, ".env.example")
	created := false

	if _, err := os.Stat(envPath); errors.Is(err, os.ErrNotExist) {
		input, err := os.ReadFile(examplePath)
		if err != nil {
			return fmt.Errorf("ler .env.example: %w", err)
		}
		if err := os.WriteFile(envPath, input, 0600); err != nil {
			return fmt.Errorf("criar .env: %w", err)
		}
		created = true
	} else if err != nil {
		return fmt.Errorf("verificar .env: %w", err)
	}

	content, err := os.ReadFile(envPath)
	if err != nil {
		return fmt.Errorf("ler .env: %w", err)
	}

	lines := strings.Split(string(content), "\n")
	found := make(map[string]bool, len(envDefaults))
	defaults := make(map[string]string, len(envDefaults))
	for _, item := range envDefaults {
		defaults[item.key] = item.value
	}

	for i, line := range lines {
		key, value, ok := parseEnvLine(line)
		if !ok {
			continue
		}
		defaultValue, isManaged := defaults[key]
		if !isManaged {
			continue
		}
		found[key] = true
		if created || strings.TrimSpace(value) == "" {
			lines[i] = key + "=" + defaultValue
		}
	}
	for _, item := range envDefaults {
		if !found[item.key] {
			lines = append(lines, item.key+"="+item.value)
		}
	}

	output := strings.Join(lines, "\n")
	if !strings.HasSuffix(output, "\n") {
		output += "\n"
	}
	return os.WriteFile(envPath, []byte(output), 0600)
}

func parseEnvLine(line string) (string, string, bool) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" || strings.HasPrefix(trimmed, "#") {
		return "", "", false
	}
	idx := strings.Index(trimmed, "=")
	if idx <= 0 {
		return "", "", false
	}
	return strings.TrimSpace(trimmed[:idx]), strings.TrimSpace(trimmed[idx+1:]), true
}

func readEnv(path string) map[string]string {
	out := make(map[string]string)
	file, err := os.Open(path)
	if err != nil {
		return out
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		key, value, ok := parseEnvLine(scanner.Text())
		if ok {
			out[key] = strings.Trim(value, `"'`)
		}
	}
	return out
}

func withProcessEnv(env map[string]string) map[string]string {
	out := make(map[string]string, len(env)+len(os.Environ()))
	for key, value := range env {
		out[key] = value
	}
	for _, item := range os.Environ() {
		key, value, ok := strings.Cut(item, "=")
		if ok && key != "" {
			out[key] = value
		}
	}
	return out
}

func envValue(env map[string]string, key, fallback string) string {
	if value := strings.TrimSpace(env[key]); value != "" {
		return value
	}
	return fallback
}

func envInt(env map[string]string, key string, fallback int) int {
	value := strings.TrimSpace(env[key])
	if value == "" {
		return fallback
	}
	var parsed int
	if _, err := fmt.Sscanf(value, "%d", &parsed); err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}

func findCommand(ctx context.Context, name string, versionArgs ...string) (commandSpec, error) {
	if _, err := exec.LookPath(name); err == nil {
		return commandSpec{name: name}, nil
	}
	if _, err := exec.LookPath("flatpak-spawn"); err == nil {
		candidate := commandSpec{name: "flatpak-spawn", args: []string{"--host", name}}
		if len(versionArgs) == 0 || commandSucceedsCommand(ctx, candidate, versionArgs...) {
			return candidate, nil
		}
	}
	return commandSpec{}, fmt.Errorf("comando obrigatorio nao encontrado no PATH nem no host: %s", name)
}

func findContainerRuntime(ctx context.Context) (containerRuntime, error) {
	if podman, err := findCommand(ctx, "podman", "--version"); err == nil {
		return containerRuntime{name: "podman", command: podman}, nil
	}
	if _, err := exec.LookPath("distrobox-host-exec"); err == nil {
		candidate := commandSpec{name: "distrobox-host-exec", args: []string{"podman"}}
		if commandSucceedsCommand(ctx, candidate, "--version") {
			return containerRuntime{name: "podman", command: candidate}, nil
		}
	}
	if docker, err := findCommand(ctx, "docker", "--version"); err == nil {
		return containerRuntime{name: "docker", command: docker}, nil
	}
	return containerRuntime{}, fmt.Errorf("Podman/Docker não encontrado. Instale um runtime de container no host ou rode fora do Distrobox.")
}

func findPython() (string, error) {
	for _, candidate := range []string{"python3", "python"} {
		if path, err := exec.LookPath(candidate); err == nil {
			return path, nil
		}
	}
	return "", fmt.Errorf("Python 3 nao encontrado no PATH")
}

func logPythonDecision(ctx context.Context) {
	python, err := findPython()
	if err != nil {
		fmt.Println("[facial] Python local nao encontrado; facial-service sera executado em container Python 3.11.")
		return
	}
	cmd := exec.CommandContext(ctx, python, "--version")
	out, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Println("[facial] Nao foi possivel detectar a versao do Python local; usando container Python 3.11.")
		return
	}
	version := strings.TrimSpace(string(out))
	if isUnsupportedDeepFacePython(version) {
		fmt.Printf("[facial] %s detectado; DeepFace sera executado em container Python 3.11.\n", version)
		return
	}
	fmt.Printf("[facial] %s detectado; usando facial-service containerizado com Python 3.11.\n", version)
}

func isUnsupportedDeepFacePython(version string) bool {
	return strings.Contains(version, "Python 3.13") || strings.Contains(version, "Python 3.14")
}

func stopOldAcruxProcesses(ctx context.Context, root string, env map[string]string, containers containerRuntime) error {
	if err := stopPreviousLauncher(root); err != nil {
		return err
	}
	for _, name := range knownAcruxContainers {
		_ = removeContainer(ctx, containers, name)
	}
	for _, port := range acruxRuntimePorts(env) {
		killPortListeners(ctx, port)
	}
	time.Sleep(500 * time.Millisecond)
	return nil
}

func acruxRuntimePorts(env map[string]string) []string {
	ports := []string{"8080", "5173", "8090"}
	for _, key := range []string{"API_PORT", "BACKEND_PORT", "FRONTEND_PORT", "FACIAL_API_PORT"} {
		if port := strings.TrimSpace(env[key]); port != "" {
			ports = append(ports, port)
		}
	}
	seen := make(map[string]struct{}, len(ports))
	unique := make([]string, 0, len(ports))
	for _, port := range ports {
		if _, ok := seen[port]; ok {
			continue
		}
		seen[port] = struct{}{}
		unique = append(unique, port)
	}
	return unique
}

func registerLauncherPID(root string) error {
	return os.WriteFile(filepath.Join(root, launcherPIDFileName), []byte(strconv.Itoa(os.Getpid())+"\n"), 0600)
}

func cleanupLauncherPID(root string, pid int) {
	path := filepath.Join(root, launcherPIDFileName)
	content, err := os.ReadFile(path)
	if err != nil {
		return
	}
	if strings.TrimSpace(string(content)) != strconv.Itoa(pid) {
		return
	}
	_ = os.Remove(path)
}

func stopPreviousLauncher(root string) error {
	path := filepath.Join(root, launcherPIDFileName)
	content, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("ler pid do launcher anterior: %w", err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(content)))
	if err != nil || pid <= 1 || pid == os.Getpid() {
		_ = os.Remove(path)
		return nil
	}
	if !processExists(pid) {
		_ = os.Remove(path)
		return nil
	}
	matches, err := processMatchesProjectRoot(pid, root)
	if err != nil {
		return fmt.Errorf("inspecionar launcher anterior %d: %w", pid, err)
	}
	if !matches {
		_ = os.Remove(path)
		return nil
	}
	if err := terminatePID(pid); err != nil {
		return fmt.Errorf("encerrar launcher anterior %d: %w", pid, err)
	}
	_ = os.Remove(path)
	return nil
}

func processExists(pid int) bool {
	err := syscall.Kill(pid, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}

func processMatchesProjectRoot(pid int, root string) (bool, error) {
	cwd, err := os.Readlink(filepath.Join("/proc", strconv.Itoa(pid), "cwd"))
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	resolvedRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		resolvedRoot = root
	}
	resolvedCWD, err := filepath.EvalSymlinks(cwd)
	if err != nil {
		resolvedCWD = cwd
	}
	return resolvedCWD == resolvedRoot, nil
}

func terminatePID(pid int) error {
	for _, signal := range []syscall.Signal{syscall.SIGTERM, syscall.SIGKILL} {
		if err := syscall.Kill(pid, signal); err != nil && !errors.Is(err, syscall.ESRCH) {
			return err
		}
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			if !processExists(pid) {
				return nil
			}
			time.Sleep(200 * time.Millisecond)
		}
	}
	if processExists(pid) {
		return fmt.Errorf("processo %d continuou ativo após SIGTERM/SIGKILL", pid)
	}
	return nil
}

func killPortListeners(ctx context.Context, port string) {
	addresses := []string{":" + port, "127.0.0.1:" + port, "localhost:" + port}
	for _, address := range addresses {
		if !tcpAvailable(address, 200*time.Millisecond) {
			continue
		}
		break
	}
	if command, err := findCommand(ctx, "fuser", "--version"); err == nil {
		cmd := exec.CommandContext(ctx, command.name, append(command.args, "-k", "-TERM", port+"/tcp")...)
		cmd.Stdout = io.Discard
		cmd.Stderr = io.Discard
		_ = cmd.Run()
		time.Sleep(500 * time.Millisecond)
		cmd = exec.CommandContext(ctx, command.name, append(command.args, "-k", "-KILL", port+"/tcp")...)
		cmd.Stdout = io.Discard
		cmd.Stderr = io.Discard
		_ = cmd.Run()
		return
	}
	if command, err := findCommand(ctx, "lsof", "-v"); err == nil {
		lsofPath := command.name
		lsofArgs := strings.Join(command.args, " ")
		if lsofArgs != "" {
			lsofPath += " " + lsofArgs
		}
		cmd := exec.CommandContext(ctx, "sh", "-c", fmt.Sprintf("%s -ti tcp:%s | xargs -r kill -TERM", lsofPath, port))
		cmd.Stdout = io.Discard
		cmd.Stderr = io.Discard
		_ = cmd.Run()
		time.Sleep(500 * time.Millisecond)
		cmd = exec.CommandContext(ctx, "sh", "-c", fmt.Sprintf("%s -ti tcp:%s | xargs -r kill -KILL", lsofPath, port))
		cmd.Stdout = io.Discard
		cmd.Stderr = io.Discard
		_ = cmd.Run()
	}
}

func ensurePostgres(ctx context.Context, env map[string]string, containers containerRuntime) error {
	target, err := postgresTargetFromEnv(env)
	if err != nil {
		return err
	}
	if !isLoopbackHost(target.host) {
		fmt.Printf("[postgres] POSTGRES_HOST=%s; launcher não iniciará container local. O backend validará a conexão configurada.\n", target.host)
		return nil
	}

	address := postgresAddress(target)
	if tcpAvailable(address, time.Second) {
		if containerExists(ctx, containers, target.container) {
			return waitForManagedPostgresReady(ctx, target, containers, 45*time.Second)
		}
		stoppedLegacy, err := stopLegacyPostgresForAcrux(ctx, target, containers)
		if err != nil {
			return err
		}
		if !stoppedLegacy {
			return validateLocalPostgresIfPossible(ctx, target)
		}
	}
	fmt.Printf("PostgreSQL não parece estar disponível em %s. Tentando iniciar via %s.\n", address, containers.name)

	if err := ensureVolume(ctx, "postgres", ".", containers, target.volume); err != nil {
		return fmt.Errorf("%s volume create %s falhou: %w", containers.name, target.volume, err)
	}
	if containerExists(ctx, containers, target.container) {
		if err := runStepCommand(ctx, "postgres", ".", containers.command, "start", target.container); err != nil {
			return fmt.Errorf("%s start %s falhou: %w", containers.name, target.container, err)
		}
	} else {
		args := []string{
			"run", "-d",
			"--name", target.container,
			"--restart", "unless-stopped",
			"--label", "acrux.os.project=Acrux OS",
			"--label", "acrux.os.service=postgres",
			"-e", "POSTGRES_DB=" + target.database,
			"-e", "POSTGRES_USER=" + target.user,
			"-e", "POSTGRES_PASSWORD=" + target.password,
			"-p", "127.0.0.1:" + target.port + ":5432",
			"-v", target.volume + ":/var/lib/postgresql/data",
			"postgres:16-alpine",
		}
		if err := runStepCommand(ctx, "postgres", ".", containers.command, args...); err != nil {
			return fmt.Errorf("%s run postgres falhou: %w", containers.name, err)
		}
	}

	return waitForManagedPostgresReady(ctx, target, containers, 45*time.Second)
}

func stopLegacyPostgresForAcrux(ctx context.Context, target postgresTarget, containers containerRuntime) (bool, error) {
	if !containerExists(ctx, containers, legacyPostgresContainerName) {
		return false, nil
	}
	legacy := postgresTarget{container: legacyPostgresContainerName, volume: legacyPostgresVolumeName}
	if err := validateManagedPostgresContainer(ctx, containers, legacy); err != nil {
		return false, fmt.Errorf("porta %s ocupada e container legado %s não passou na validação: %w", postgresAddress(target), legacyPostgresContainerName, err)
	}
	publishesPort, err := containerPublishesPort(ctx, containers, legacyPostgresContainerName, "5432/tcp", target.port)
	if err != nil {
		return false, fmt.Errorf("não foi possível inspecionar portas de %s: %w", legacyPostgresContainerName, err)
	}
	if !publishesPort {
		return false, nil
	}
	running, err := commandOutputCommand(ctx, containers.command, "inspect", "-f", "{{.State.Running}}", legacyPostgresContainerName)
	if err != nil {
		return false, fmt.Errorf("não foi possível inspecionar estado de %s: %w", legacyPostgresContainerName, err)
	}
	if strings.TrimSpace(running) != "true" {
		return false, nil
	}
	fmt.Printf("[postgres] container legado %s ocupa %s; parando sem remover dados.\n", legacyPostgresContainerName, postgresAddress(target))
	fmt.Printf("[postgres] volume legado %s será preservado.\n", legacyPostgresVolumeName)
	if err := runStepCommand(ctx, "postgres", ".", containers.command, "stop", legacyPostgresContainerName); err != nil {
		return false, fmt.Errorf("%s stop %s falhou: %w", containers.name, legacyPostgresContainerName, err)
	}
	time.Sleep(800 * time.Millisecond)
	if tcpAvailable(postgresAddress(target), time.Second) {
		return false, fmt.Errorf("porta %s continua ocupada após parar %s", postgresAddress(target), legacyPostgresContainerName)
	}
	return true, nil
}

func containerPublishesPort(ctx context.Context, containers containerRuntime, name, containerPort, hostPort string) (bool, error) {
	raw, err := commandOutputCommand(ctx, containers.command, "inspect", "-f", "{{json .HostConfig.PortBindings}}", name)
	if err != nil {
		return false, err
	}
	return portBindingsPublish(raw, containerPort, hostPort)
}

func portBindingsPublish(raw, containerPort, hostPort string) (bool, error) {
	var bindings map[string][]struct {
		HostPort string
	}
	if err := json.Unmarshal([]byte(raw), &bindings); err != nil {
		return false, fmt.Errorf("resposta inválida ao inspecionar portas: %w", err)
	}
	for _, binding := range bindings[containerPort] {
		if binding.HostPort == hostPort {
			return true, nil
		}
	}
	return false, nil
}

func ensureFrontendDependencies(ctx context.Context, root string, npm commandSpec) error {
	frontendDir := filepath.Join(root, "frontend")
	nodeModules := filepath.Join(frontendDir, "node_modules")
	packageLock := filepath.Join(frontendDir, "package-lock.json")
	npmLock := filepath.Join(nodeModules, ".package-lock.json")
	if dirInfo, err := os.Stat(nodeModules); err == nil && dirInfo.IsDir() {
		if _, err := os.Stat(packageLock); err == nil {
			if _, err := os.Stat(npmLock); err == nil {
				fmt.Println("[frontend] dependências já instaladas; pulando npm install.")
				return nil
			}
		}
	}
	return runStepCommand(ctx, "frontend", frontendDir, npm, "install")
}

func ensureVolume(ctx context.Context, prefix, dir string, containers containerRuntime, name string) error {
	if containers.name == "podman" {
		return runStepCommand(ctx, prefix, dir, containers.command, "volume", "create", "--ignore", name)
	}
	if commandSucceedsCommand(ctx, containers.command, "volume", "inspect", name) {
		return nil
	}
	return runStepCommand(ctx, prefix, dir, containers.command, "volume", "create", name)
}

func containerExists(ctx context.Context, containers containerRuntime, name string) bool {
	if containers.name == "podman" {
		return commandSucceedsCommand(ctx, containers.command, "container", "exists", name)
	}
	return commandSucceedsCommand(ctx, containers.command, "container", "inspect", name)
}

func removeContainer(ctx context.Context, containers containerRuntime, name string) bool {
	return commandSucceedsCommand(ctx, containers.command, "rm", "-f", name)
}

func buildFacialContainer(ctx context.Context, root string, containers containerRuntime) error {
	return runStepCommand(ctx, "facial", root, containers.command, "build", "-t", "acrux-os-facial-service", "./facial-service")
}

func resetDevDatabase(ctx context.Context, env map[string]string, containers containerRuntime) error {
	target, err := postgresTargetFromEnv(env)
	if err != nil {
		return err
	}
	if err := validateDevResetTarget(target, env); err != nil {
		return err
	}

	fmt.Println("[postgres] reset destrutivo local confirmado")
	fmt.Printf("[postgres] host: %s\n", target.host)
	fmt.Printf("[postgres] porta: %s\n", target.port)
	fmt.Printf("[postgres] database: %s\n", target.database)
	fmt.Printf("[postgres] usuário: %s\n", target.user)
	fmt.Printf("[postgres] container: %s\n", target.container)
	fmt.Printf("[postgres] volume: %s\n", target.volume)

	address := postgresAddress(target)
	exists := containerExists(ctx, containers, target.container)
	if tcpAvailable(address, time.Second) && !exists {
		return fmt.Errorf("porta %s está ocupada, mas o container %s não existe; reset abortado para não tocar em PostgreSQL não gerenciado", address, target.container)
	}
	if exists {
		if err := validateManagedPostgresContainer(ctx, containers, target); err != nil {
			return err
		}
		fmt.Printf("[postgres] removendo container local %s...\n", target.container)
		if err := runStepCommand(ctx, "postgres", ".", containers.command, "rm", "-f", target.container); err != nil {
			return fmt.Errorf("%s rm -f %s falhou: %w", containers.name, target.container, err)
		}
		time.Sleep(800 * time.Millisecond)
		if tcpAvailable(address, time.Second) {
			return fmt.Errorf("porta %s continua ocupada após remover %s; reset abortado antes de apagar o volume", address, target.container)
		}
	} else {
		fmt.Printf("[postgres] container %s não existe; nada para remover.\n", target.container)
	}

	if volumeExists(ctx, containers, target.volume) {
		fmt.Printf("[postgres] removendo volume local %s...\n", target.volume)
		if err := runStepCommand(ctx, "postgres", ".", containers.command, "volume", "rm", "-f", target.volume); err != nil {
			return fmt.Errorf("%s volume rm -f %s falhou: %w", containers.name, target.volume, err)
		}
	} else {
		fmt.Printf("[postgres] volume %s não existe; nada para remover.\n", target.volume)
	}
	fmt.Println("[postgres] banco local apagado; o launcher recriará PostgreSQL e o backend aplicará o schema do zero.")
	return nil
}

func postgresTargetFromEnv(env map[string]string) (postgresTarget, error) {
	target := postgresTarget{
		host:      envValue(env, "POSTGRES_HOST", "localhost"),
		port:      envValue(env, "POSTGRES_PORT", "5432"),
		database:  envValue(env, "POSTGRES_DB", "acrux_os"),
		user:      envValue(env, "POSTGRES_USER", "acrux"),
		password:  envValue(env, "POSTGRES_PASSWORD", "acrux_dev_password"),
		sslMode:   envValue(env, "POSTGRES_SSLMODE", "disable"),
		container: postgresContainerName,
		volume:    postgresVolumeName,
	}
	if rawURL := strings.TrimSpace(env["DATABASE_URL"]); rawURL != "" {
		parsed, err := url.Parse(rawURL)
		if err != nil {
			return postgresTarget{}, fmt.Errorf("DATABASE_URL inválida: %w", err)
		}
		if parsed.Scheme != "postgres" && parsed.Scheme != "postgresql" {
			return postgresTarget{}, fmt.Errorf("DATABASE_URL deve usar postgres:// ou postgresql://")
		}
		target.databaseURL = rawURL
		if parsed.Hostname() != "" {
			target.host = parsed.Hostname()
		}
		if parsed.Port() != "" {
			target.port = parsed.Port()
		}
		if parsed.User != nil {
			if parsed.User.Username() != "" {
				target.user = parsed.User.Username()
			}
			if password, ok := parsed.User.Password(); ok {
				target.password = password
			}
		}
		if database := strings.TrimPrefix(parsed.EscapedPath(), "/"); database != "" {
			unescaped, err := url.PathUnescape(database)
			if err != nil {
				return postgresTarget{}, fmt.Errorf("database em DATABASE_URL inválido: %w", err)
			}
			target.database = unescaped
		}
		if sslMode := parsed.Query().Get("sslmode"); sslMode != "" {
			target.sslMode = sslMode
		}
	}
	target.host = strings.TrimSpace(target.host)
	target.port = strings.TrimSpace(target.port)
	target.database = strings.TrimSpace(target.database)
	target.user = strings.TrimSpace(target.user)
	target.password = strings.TrimSpace(target.password)
	target.sslMode = strings.TrimSpace(target.sslMode)
	if target.host == "" {
		target.host = "localhost"
	}
	if target.port == "" {
		target.port = "5432"
	}
	port, err := strconv.Atoi(target.port)
	if err != nil || port <= 0 || port > 65535 {
		return postgresTarget{}, fmt.Errorf("POSTGRES_PORT inválida: %s", target.port)
	}
	if target.database == "" || target.user == "" || target.password == "" {
		return postgresTarget{}, fmt.Errorf("POSTGRES_DB, POSTGRES_USER e POSTGRES_PASSWORD são obrigatórios")
	}
	if target.sslMode == "" {
		target.sslMode = "disable"
	}
	return target, nil
}

func postgresAddress(target postgresTarget) string {
	host := target.host
	if host == "" {
		host = "localhost"
	}
	return net.JoinHostPort(host, target.port)
}

func validateDevResetTarget(target postgresTarget, env map[string]string) error {
	if !isLoopbackHost(target.host) {
		return fmt.Errorf("reset bloqueado: host %q não é local", target.host)
	}
	if target.database != "acrux_os" && !strings.HasPrefix(target.database, "acrux_os_") {
		return fmt.Errorf("reset bloqueado: database %q não parece pertencer ao Acrux OS local", target.database)
	}
	if target.container != postgresContainerName || target.volume != postgresVolumeName {
		return fmt.Errorf("reset bloqueado: container/volume não correspondem aos nomes gerenciados pelo Acrux OS")
	}
	sslMode := strings.ToLower(target.sslMode)
	if sslMode == "require" || sslMode == "verify-ca" || sslMode == "verify-full" {
		return fmt.Errorf("reset bloqueado: sslmode=%s é típico de banco remoto", target.sslMode)
	}

	checks := []struct {
		name  string
		value string
	}{
		{name: "APP_ENV", value: envValue(env, "APP_ENV", "development")},
		{name: "DATABASE_URL", value: target.databaseURL},
		{name: "POSTGRES_HOST", value: target.host},
		{name: "POSTGRES_DB", value: target.database},
		{name: "POSTGRES_USER", value: target.user},
		{name: "POSTGRES_SSLMODE", value: target.sslMode},
	}
	for _, check := range checks {
		if forbiddenMarker(check.value) != "" {
			return fmt.Errorf("reset bloqueado: %s contém marcador remoto/produção (%s)", check.name, forbiddenMarker(check.value))
		}
	}
	return nil
}

func forbiddenMarker(value string) string {
	lower := strings.ToLower(value)
	for _, marker := range []string{"prod", "production", "staging", "railway", "render", "supabase", "neon", "rds", "aws"} {
		if strings.Contains(lower, marker) {
			return marker
		}
	}
	return ""
}

func isLoopbackHost(host string) bool {
	host = strings.Trim(strings.TrimSpace(host), "[]")
	if host == "" || strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func validateManagedPostgresContainer(ctx context.Context, containers containerRuntime, target postgresTarget) error {
	image, err := commandOutputCommand(ctx, containers.command, "inspect", "-f", "{{.Config.Image}}", target.container)
	if err != nil {
		return fmt.Errorf("não foi possível inspecionar %s: %w", target.container, err)
	}
	if !strings.Contains(strings.ToLower(image), "postgres") {
		return fmt.Errorf("reset bloqueado: container %s usa imagem %q, não PostgreSQL", target.container, image)
	}
	mounts, err := commandOutputCommand(ctx, containers.command, "inspect", "-f", "{{range .Mounts}}{{println .Name}}{{end}}", target.container)
	if err != nil {
		return fmt.Errorf("não foi possível inspecionar volumes de %s: %w", target.container, err)
	}
	if !lineEquals(mounts, target.volume) {
		return fmt.Errorf("reset bloqueado: container %s não usa o volume esperado %s", target.container, target.volume)
	}
	return nil
}

func lineEquals(output, expected string) bool {
	for _, line := range strings.Split(output, "\n") {
		if strings.TrimSpace(line) == expected {
			return true
		}
	}
	return false
}

func volumeExists(ctx context.Context, containers containerRuntime, name string) bool {
	return commandSucceedsCommand(ctx, containers.command, "volume", "inspect", name)
}

func waitForManagedPostgresReady(ctx context.Context, target postgresTarget, containers containerRuntime, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if commandSucceedsCommand(ctx, containers.command, "exec", target.container, "pg_isready", "-U", target.user, "-d", target.database) &&
			commandSucceedsCommand(ctx, containers.command, "exec", target.container, "psql", "-U", target.user, "-d", target.database, "-v", "ON_ERROR_STOP=1", "-c", "SELECT 1") {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
	return fmt.Errorf("PostgreSQL não ficou pronto em %s no container %s", timeout, target.container)
}

func validateLocalPostgresIfPossible(ctx context.Context, target postgresTarget) error {
	pgIsReady, err := findCommand(ctx, "pg_isready", "--version")
	if err != nil {
		fmt.Println("[postgres] pg_isready não encontrado; backend validará credenciais/database do PostgreSQL local.")
		return nil
	}
	if commandSucceedsCommand(ctx, pgIsReady, "-h", target.host, "-p", target.port, "-U", target.user, "-d", target.database) {
		return nil
	}
	return fmt.Errorf("PostgreSQL local respondeu na porta %s, mas pg_isready falhou para user=%s db=%s", target.port, target.user, target.database)
}

func commandSucceeds(ctx context.Context, name string, args ...string) bool {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	return cmd.Run() == nil
}

func commandSucceedsCommand(ctx context.Context, command commandSpec, args ...string) bool {
	return commandSucceeds(ctx, command.name, append(command.args, args...)...)
}

func commandOutputCommand(ctx context.Context, command commandSpec, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, command.name, append(command.args, args...)...)
	output, err := cmd.CombinedOutput()
	text := strings.TrimSpace(string(output))
	if err != nil {
		if text == "" {
			return "", err
		}
		return "", fmt.Errorf("%w: %s", err, text)
	}
	return text, nil
}

func tcpAvailable(address string, timeout time.Duration) bool {
	conn, err := net.DialTimeout("tcp", address, timeout)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

func waitForHTTP(ctx context.Context, url string, timeout time.Duration) error {
	client := &http.Client{Timeout: 2 * time.Second}
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return err
		}
		resp, err := client.Do(req)
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
	return fmt.Errorf("timeout aguardando healthcheck")
}

func waitForHTTPOrProcess(ctx context.Context, url string, timeout time.Duration, errCh <-chan error) error {
	client := &http.Client{Timeout: 2 * time.Second}
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		select {
		case err := <-errCh:
			return err
		default:
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return err
		}
		resp, err := client.Do(req)
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				return nil
			}
		}
		select {
		case err := <-errCh:
			return err
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
	return fmt.Errorf("timeout aguardando %s", url)
}

func runStep(ctx context.Context, prefix, dir, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("stdout: %w", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("stderr: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return err
	}

	var wg sync.WaitGroup
	wg.Add(2)
	go scanWithPrefix(&wg, prefix, stdout, os.Stdout)
	go scanWithPrefix(&wg, prefix, stderr, os.Stderr)

	waitErr := cmd.Wait()
	wg.Wait()
	return waitErr
}

func runStepCommand(ctx context.Context, prefix, dir string, command commandSpec, args ...string) error {
	return runStep(ctx, prefix, dir, command.name, append(command.args, args...)...)
}

func startProcess(ctx context.Context, wg *sync.WaitGroup, errCh chan<- error, prefix, dir, name string, args ...string) {
	wg.Add(1)
	go func() {
		defer wg.Done()

		cmd := exec.CommandContext(ctx, name, args...)
		cmd.Dir = dir
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

		stdout, err := cmd.StdoutPipe()
		if err != nil {
			errCh <- fmt.Errorf("%s stdout: %w", prefix, err)
			return
		}
		stderr, err := cmd.StderrPipe()
		if err != nil {
			errCh <- fmt.Errorf("%s stderr: %w", prefix, err)
			return
		}
		if err := cmd.Start(); err != nil {
			errCh <- fmt.Errorf("%s start: %w", prefix, err)
			return
		}

		go terminateProcessGroupOnCancel(ctx, cmd)

		var pipes sync.WaitGroup
		pipes.Add(2)
		go scanWithPrefix(&pipes, prefix, stdout, os.Stdout)
		go scanWithPrefix(&pipes, prefix, stderr, os.Stderr)

		waitErr := cmd.Wait()
		pipes.Wait()
		if ctx.Err() != nil {
			return
		}
		if waitErr != nil {
			errCh <- fmt.Errorf("%s: %w", prefix, waitErr)
			return
		}
		errCh <- fmt.Errorf("%s encerrou", prefix)
	}()
}

func startProcessCommand(ctx context.Context, wg *sync.WaitGroup, errCh chan<- error, prefix, dir string, command commandSpec, args ...string) {
	startProcess(ctx, wg, errCh, prefix, dir, command.name, append(command.args, args...)...)
}

func terminateProcessGroupOnCancel(ctx context.Context, cmd *exec.Cmd) {
	<-ctx.Done()
	if cmd.Process == nil {
		return
	}
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
	time.Sleep(2 * time.Second)
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
}

func scanWithPrefix(wg *sync.WaitGroup, prefix string, input io.Reader, output io.Writer) {
	defer wg.Done()
	scanner := bufio.NewScanner(input)
	for scanner.Scan() {
		fmt.Fprintf(output, "[%s] %s\n", prefix, scanner.Text())
	}
	if err := scanner.Err(); err != nil && !errors.Is(err, os.ErrClosed) {
		fmt.Fprintf(output, "[%s] erro ao ler log: %v\n", prefix, err)
	}
}

func exitf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
