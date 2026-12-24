import { NestFactory } from '@nestjs/core';
import { Logger, ValidationPipe } from '@nestjs/common';
import { ConfigService } from '@nestjs/config';
import { AppModule } from './app.module';

async function bootstrap() {
	const app = await NestFactory.create(AppModule);
	app.enableCors();
	// Reject requests with unknown or invalid parameters before they reach a controller.
	app.useGlobalPipes(new ValidationPipe({
		whitelist: true,
		forbidNonWhitelisted: true,
		transform: true,
	}));

	const port = app.get(ConfigService).get<number>('PORT') || 3000;
	await app.listen(port);
	Logger.log(`Listening on http://localhost:${port}`, 'Bootstrap');
}

bootstrap();
