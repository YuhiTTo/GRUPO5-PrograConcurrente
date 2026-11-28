// Types mirroring the API contract in odd/tasks/tb2-completo.md.

export type Role = 'analista' | 'admin'

export interface Session {
  token: string
  usuario: string
  rol: Role
  expira: string
}

export interface Health {
  estado: string
  servicio: string
  mongo?: boolean
  redis?: boolean
  coordinador?: boolean
}

export interface PredictionSummary {
  id: string
  ocid: string
  titulo: string
  metodo: string
  categoria: string
  probabilidad: number
  clase_predicha: 0 | 1
  umbral: number
  fecha_consulta: string
}

export interface GroupCount {
  clave: string
  total: number
  alto_riesgo: number
}

export interface Statistics {
  total: number
  alto_riesgo: number
  bajo_riesgo: number
  probabilidad_promedio: number
  por_categoria: GroupCount[]
  por_metodo: GroupCount[]
  ultimas_24h: number
}

export interface Confusion {
  vp: number
  vn: number
  fp: number
  fn: number
  exactitud: number
  precision: number
  recall: number
  f1: number
  total?: number
}

export interface EpochHistory {
  epoca: number
  loss_validacion: number
  auc_roc_validacion: number
}

export interface ModelInfo {
  descripcion: string
  anio_inicio_entrenamiento: number
  anio_fin_entrenamiento: number
  anio_validacion: number
  registros_entrenamiento: number
  registros_validacion: number
  umbral: number
  auc_validacion: number
  auc_prueba: number
  ap_validacion: number
  ap_prueba: number
  validacion: Confusion
  prueba: Confusion
  historial: EpochHistory[]
}

export interface ParallelPoint {
  workers: number
  tiempo_ms: number
  aceleracion: number
  eficiencia: number
}

export interface ClusterPoint {
  workers: number
  tiempo_ms_promedio: number
  repeticiones: number
}

export interface Benchmark {
  paralelo: ParallelPoint[]
  cluster: ClusterPoint[]
}

export type CoordinatorState = 'esperando' | 'listo' | 'entrenando' | 'error'

export interface WorkerNode {
  id: string
  direccion: string
  conectado_desde: string
  lotes: number
  ultimo_ms: number
  promedio_ms: number
}

export interface TrainingJob {
  id: string
  epocas: number
  lote: number
  epoca: number
  lote_actual: number
  total_lotes: number
  /** Percentage from 0 to 100. */
  progreso: number
  inicio: string
  duracion_ms: number
  error?: string
  estado?: 'en_curso' | 'completado' | 'error'
  workers?: number
}

export interface JobHistory {
  id: string
  workers: number
  epocas: number
  lote: number
  duracion_ms: number
  fin: string
}

export interface LogEntry {
  hora: string
  nivel: string
  origen: string
  mensaje: string
}

export interface ApiMetrics {
  cpu_porcentaje: number
  memoria_mb: number
  goroutines: number
  solicitudes: number
  latencia_ms: { p50: number; p95: number; p99: number }
  cache: { aciertos: number; fallos: number }
  inicio: string
}

export interface ClusterStatus {
  coordinador: {
    disponible: boolean
    estado: CoordinatorState
    workers: WorkerNode[]
    trabajo: TrainingJob | null
    historial: JobHistory[]
  }
  api: ApiMetrics
  logs: LogEntry[]
}

export type RealtimeMessage =
  | { tipo: 'metricas'; hora: string; datos: ClusterStatus }
  | { tipo: 'prediccion'; hora: string; datos: { id: string; ocid: string; titulo: string; probabilidad: number; clase_predicha: 0 | 1 } }
  | { tipo: 'entrenamiento'; hora: string; datos: TrainingJob | null }
  | { tipo: 'log'; hora: string; datos: LogEntry }
