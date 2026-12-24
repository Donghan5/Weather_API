import { Module } from '@nestjs/common';
import { ConfigModule } from '@nestjs/config';
import { RedisModule } from './redis/redis.module';
import { WeatherModule } from './weather/weather.module';

@Module({
	imports: [
		// The .env file is in the repository root, shared with the Go server.
		ConfigModule.forRoot({ isGlobal: true, envFilePath: '../../.env' }),
		RedisModule,
		WeatherModule,
	],
})
export class AppModule {}
