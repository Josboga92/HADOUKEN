import { CommonModule } from '@angular/common';
import { ChangeDetectorRef, Component, OnDestroy, OnInit } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { forkJoin, Subscription } from 'rxjs';
import { MarketService } from './market.service';
import {
  buildHeadline,
  currencyName,
  formatCompact,
  formatCount,
  formatLongDate,
  formatNumber,
  formatPercent,
  formatPrice,
  formatTime,
  Headline,
  linePath,
  trendClass,
} from './format';
import { Asset, Dashboard, EventItem, FXRate, HistoryPoint } from './models';

/** Unidad del conversor: cuántas unidades de ella equivalen a 1 USD. */
interface ConverterUnit {
  code: string;
  label: string;
  perUsd: number;
}

@Component({
  imports: [CommonModule, FormsModule],
  selector: 'app-root',
  styleUrl: './app.scss',
  templateUrl: './app.html',
})
export class App implements OnInit, OnDestroy {
  authenticated = false;
  loading = true;
  refreshing = false;
  loginError = '';
  dashboardError = '';
  username = '';
  password = '';
  search = '';
  page = 1;
  readonly pageSize = 50;
  totalAssets = 0;
  assets: Asset[] = [];
  fxRates: FXRate[] = [];
  events: EventItem[] = [];
  dashboard: Dashboard | null = null;
  selectedAsset: Asset | null = null;
  history: HistoryPoint[] = [];
  /** Activos principales (página 1 sin búsqueda) para el conversor. */
  topAssets: Asset[] = [];
  convAmount = '1000';
  convFrom = 'USD';
  convTo = 'EUR';
  readonly formatPrice = formatPrice;
  readonly formatCompact = formatCompact;
  readonly formatPercent = formatPercent;
  readonly formatNumber = formatNumber;
  readonly formatCount = formatCount;
  readonly formatTime = formatTime;
  readonly trendClass = trendClass;
  readonly currencyName = currencyName;
  private pollHandle: number | undefined;
  private searchHandle: number | undefined;
  private activeRequest?: Subscription;

  constructor(
    private readonly market: MarketService,
    private readonly cdr: ChangeDetectorRef,
  ) {}

  /**
   * La app corre sin zone.js (zoneless, default de Angular 21+): los cambios
   * hechos dentro de callbacks HTTP o timers no se pintan solos. Hay que
   * avisarle a Angular después de cada actualización asíncrona.
   */
  private render(): void {
    this.cdr.markForCheck();
  }

  ngOnInit(): void {
    this.market.session().subscribe({
      next: () => this.openDashboard(),
      error: () => {
        this.loading = false;
        this.authenticated = false;
        this.render();
      },
    });
  }

  ngOnDestroy(): void {
    if (this.pollHandle !== undefined) {
      window.clearInterval(this.pollHandle);
    }
    if (this.searchHandle !== undefined) {
      window.clearTimeout(this.searchHandle);
    }
    this.activeRequest?.unsubscribe();
  }

  login(): void {
    this.loginError = '';
    this.loading = true;
    this.market.login(this.username.trim(), this.password).subscribe({
      next: () => {
        this.password = '';
        this.openDashboard();
      },
      error: (error: { status?: number; error?: { error?: string } }) => {
        this.loading = false;
        this.loginError =
          error.status === 429
            ? 'Demasiados intentos. Esperá un minuto y probá de nuevo.'
            : 'Usuario o contraseña incorrectos.';
        this.render();
      },
    });
  }

  logout(): void {
    this.market.logout().subscribe({
      next: () => this.closeDashboard(),
      error: () => this.closeDashboard(),
    });
  }

  openDashboard(): void {
    this.authenticated = true;
    this.loading = false;
    this.render();
    this.refresh();
    if (this.pollHandle === undefined) {
      this.pollHandle = window.setInterval(() => this.refresh(), 60_000);
    }
  }

  closeDashboard(): void {
    this.authenticated = false;
    this.loading = false;
    this.dashboard = null;
    this.assets = [];
    this.events = [];
    this.fxRates = [];
    this.selectedAsset = null;
    this.history = [];
    if (this.pollHandle !== undefined) {
      window.clearInterval(this.pollHandle);
      this.pollHandle = undefined;
    }
    this.render();
  }

  refresh(): void {
    if (this.refreshing) {
      return;
    }
    this.refreshing = true;
    this.dashboardError = '';
    this.render();
    this.activeRequest = forkJoin({
      dashboard: this.market.dashboard(),
      assets: this.market.assets(this.page, this.pageSize, this.search),
      events: this.market.events(),
    }).subscribe({
      next: ({ dashboard, assets, events }) => {
        this.dashboard = dashboard;
        this.fxRates = dashboard.fx;
        this.assets = assets.items;
        this.totalAssets = assets.total;
        if (this.page === 1 && !this.search) {
          this.topAssets = assets.items.slice(0, 10);
        }
        this.events = events.items;
        if (!this.selectedAsset && this.assets.length > 0) {
          this.selectAsset(this.assets[0]);
        } else if (this.selectedAsset) {
          this.selectedAsset =
            this.assets.find((asset) => asset.id === this.selectedAsset?.id) ??
            this.selectedAsset;
        }
        this.refreshing = false;
        this.loading = false;
        this.render();
      },
      error: (error: { status?: number }) => {
        this.refreshing = false;
        this.loading = false;
        if (error.status === 401) {
          this.closeDashboard();
          return;
        }
        this.dashboardError = 'No se pudo actualizar el panel. Revisá el backend.';
        this.render();
      },
    });
  }

  onSearch(value: string): void {
    this.search = value;
    this.page = 1;
    if (this.searchHandle !== undefined) {
      window.clearTimeout(this.searchHandle);
    }
    this.searchHandle = window.setTimeout(() => this.refresh(), 300);
  }

  changePage(delta: number): void {
    const lastPage = Math.max(1, Math.ceil(this.totalAssets / this.pageSize));
    this.page = Math.min(lastPage, Math.max(1, this.page + delta));
    this.refresh();
  }

  selectAsset(asset: Asset): void {
    this.selectedAsset = asset;
    this.history = [];
    this.market.history(asset.id, 24).subscribe({
      next: (result) => {
        this.history = result.items;
        this.render();
      },
      error: () => {
        this.history = [];
        this.render();
      },
    });
  }

  get chartValues(): number[] {
    if (this.history.length > 1) {
      return this.history.map((point) => point.price);
    }
    return this.selectedAsset?.sparkline_7d ?? [];
  }

  get chartIsLocal(): boolean {
    return this.history.length > 1;
  }

  get chartSource(): string {
    return this.chartIsLocal ? 'Historial local · últimas 24 h' : 'Tendencia del proveedor · 7 días';
  }

  get chartAxis(): string[] {
    return this.chartIsLocal ? ['Hace 24 h', 'Hace 12 h', 'Ahora'] : ['Hace 7 días', 'Hace 3 días', 'Ahora'];
  }

  get chartUp(): boolean {
    const values = this.chartValues;
    return values.length > 1 && values[values.length - 1] >= values[0];
  }

  get chartPath(): string {
    return linePath(this.chartValues, 1000, 240, 8);
  }

  sparkPath(asset: Asset): string {
    return linePath(asset.sparkline_7d ?? [], 120, 32);
  }

  sparkUp(asset: Asset): boolean {
    const values = asset.sparkline_7d ?? [];
    return values.length < 2 || values[values.length - 1] >= values[0];
  }

  get headline(): Headline | null {
    const asset = this.selectedAsset;
    return asset ? buildHeadline(asset.name, asset.change_24h, asset.change_7d) : null;
  }

  get todayLabel(): string {
    return formatLongDate();
  }

  get marketSource(): string {
    return this.dashboard?.sync?.market_source || 'CoinGecko';
  }

  get lastPage(): number {
    return Math.max(1, Math.ceil(this.totalAssets / this.pageSize));
  }

  /** Par destacado en la fila de cifras: el euro si está, si no el primero. */
  get featuredRate(): FXRate | undefined {
    return this.fxRates.find((rate) => rate.currency === 'EUR') ?? this.fxRates[0];
  }

  get fxDate(): string {
    return this.fxRates[0]?.rate_date ?? '';
  }

  get converterUnits(): ConverterUnit[] {
    const units: ConverterUnit[] = [{ code: 'USD', label: 'USD · Dólar', perUsd: 1 }];
    for (const rate of this.fxRates) {
      units.push({ code: rate.currency, label: `${rate.currency} · ${currencyName(rate.currency)}`, perUsd: rate.rate });
    }
    for (const asset of this.topAssets) {
      if (asset.price > 0 && !units.some((unit) => unit.code === asset.symbol)) {
        units.push({ code: asset.symbol, label: `${asset.symbol} · ${asset.name}`, perUsd: 1 / asset.price });
      }
    }
    return units;
  }

  get converterResult(): string {
    const amount = Number(this.convAmount.replace(/\./g, '').replace(',', '.'));
    const units = this.converterUnits;
    const from = units.find((unit) => unit.code === this.convFrom);
    const to = units.find((unit) => unit.code === this.convTo);
    if (!from || !to || !Number.isFinite(amount)) {
      return '—';
    }
    return formatNumber((amount / from.perUsd) * to.perUsd);
  }

  swapConverter(): void {
    [this.convFrom, this.convTo] = [this.convTo, this.convFrom];
  }

  trackAsset(_: number, asset: Asset): string {
    return asset.id;
  }

  trackFX(_: number, rate: FXRate): string {
    return rate.currency;
  }

  trackEvent(_: number, event: EventItem): number {
    return event.id;
  }
}
