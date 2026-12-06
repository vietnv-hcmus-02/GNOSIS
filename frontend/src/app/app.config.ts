import { ApplicationConfig, provideBrowserGlobalErrorListeners, provideZonelessChangeDetection } from '@angular/core';
import { provideRouter } from '@angular/router';
import { InMemoryCache, HttpLink } from '@apollo/client/core';
import { provideApollo } from 'apollo-angular';
import { provideMarkdown } from 'ngx-markdown';
import { routes } from './app.routes';

export const appConfig: ApplicationConfig = {
  providers: [
    provideZonelessChangeDetection(),
    provideBrowserGlobalErrorListeners(),
    provideRouter(routes),
    provideApollo(() => ({
      cache: new InMemoryCache(),
      link: new HttpLink({ uri: '/graphql' }),
    })),
    provideMarkdown(),
  ]
};
