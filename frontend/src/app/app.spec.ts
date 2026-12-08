import { provideHttpClient } from '@angular/common/http';
import {
  HttpTestingController,
  provideHttpClientTesting,
} from '@angular/common/http/testing';
import { provideZonelessChangeDetection } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { App } from './app';

describe('App', () => {
  let http: HttpTestingController;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [App],
      providers: [
        provideZonelessChangeDetection(),
        provideHttpClient(),
        provideHttpClientTesting(),
      ],
    }).compileComponents();
    http = TestBed.inject(HttpTestingController);
  });

  it('muestra el login habilitado cuando no hay sesión', async () => {
    const fixture = TestBed.createComponent(App);
    fixture.autoDetectChanges();
    await fixture.whenStable();

    http
      .expectOne('/api/v1/session')
      .flush({ error: 'No hay una sesión activa' }, { status: 401, statusText: 'Unauthorized' });
    await fixture.whenStable();

    const button = fixture.nativeElement.querySelector('.login-submit') as HTMLButtonElement;
    expect(button.disabled).toBe(false);
    expect(button.textContent).toContain('Ingresar al panel');
  });

  it('pasa al dashboard tras un login correcto sin interacción extra', async () => {
    const fixture = TestBed.createComponent(App);
    fixture.autoDetectChanges();
    await fixture.whenStable();
    http.expectOne('/api/v1/session').flush({}, { status: 401, statusText: 'Unauthorized' });
    await fixture.whenStable();

    const app = fixture.componentInstance;
    app.username = 'JOS';
    app.password = 'secret';
    app.login();
    http.expectOne('/api/v1/login').flush({ username: 'JOS' });
    await fixture.whenStable();

    expect(fixture.nativeElement.querySelector('.login-panel')).toBeNull();
    http.match(() => true);
  });

  it('ofrece crear cuenta cuando el backend habilita el registro', async () => {
    const fixture = TestBed.createComponent(App);
    fixture.autoDetectChanges();
    await fixture.whenStable();
    http.expectOne('/api/v1/config').flush({ signup_enabled: true });
    http.expectOne('/api/v1/session').flush({}, { status: 401, statusText: 'Unauthorized' });
    await fixture.whenStable();

    const tabs = fixture.nativeElement.querySelectorAll('.login-tabs .tab') as NodeListOf<HTMLButtonElement>;
    expect(tabs.length).toBe(2);
    tabs[1].click();
    await fixture.whenStable();
    const button = fixture.nativeElement.querySelector('.login-submit') as HTMLButtonElement;
    expect(button.textContent).toContain('Crear cuenta');
  });
});
