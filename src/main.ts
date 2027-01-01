import { bootstrapApplication } from '@angular/platform-browser';
import { appConfig } from './app/app.config';
import { App } from './app/app';
import { holdServerBody, warmLandingPage } from './app/core/first-paint';

holdServerBody();
warmLandingPage(location.pathname);

bootstrapApplication(App, appConfig)
  .catch((err) => console.error(err));
